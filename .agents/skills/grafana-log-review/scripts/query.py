#!/usr/bin/env python3
"""只读查询 Grafana 的 Loki 数据源，按服务输出脱敏候选证据。"""

import argparse
import base64
from datetime import datetime, timedelta, timezone
import http.client
import json
import os
from pathlib import Path
import re
import sys
from urllib.parse import urlencode, urlsplit

# 项目自带的 Compose 仅将 Grafana 映射到回环地址。
ROOT = Path(__file__).resolve().parents[4]
LOCAL = "http://127.0.0.1:3000"
# 同时覆盖 go-zero JSON、带颜色文本、RPC 和 HTTP 异常。关键词仅做召回。
SIGNALS = (
    r"(?i)error|fatal|panic|severe|critical|exception|failed|failure|"
    r"deadline exceeded|timed? ?out|connection (refused|reset)|"
    r"too many connections|deadlock|unavailable|no such host|"
    r"(http|status).{0,40}\b5[0-9]{2}\b|"
    r'"(code|status_code)"\s*:\s*"?([45][0-9]{2}|4000|100001)\b|'
    r"错误|失败|超时|拒绝连接"
)
ANSI = re.compile(r"\x1b\[[0-9;]*[a-zA-Z]")
SECRET = re.compile(
    r"""(?i)(?:["']?\b(?:authorization|cookie|set-cookie|password|passwd|pwd|"""
    r"""[\w-]*token|api[_-]?key|[\w-]*secret|session[_-]?id|phone|email|"""
    r"""body|payload|headers?|params|dsn)\b["']?\s*[:=])|\b(?:bearer|basic)\s+"""
)


def redact(value):
    """对日志片段去除终端控制符，遇到敏感字段时舍弃后续内容。"""
    text = " ".join(ANSI.sub("", str(value)).split())
    text = re.sub(r"\S+@(?:tcp\(|unix\()\S*|\S+://[^\s/]*@|\S+@\S+\.\S+", "[隐藏]", text)
    text = re.sub(r"\?[^\s]+", "?[隐藏]", text)
    text = re.sub(r"\beyJ[\w-]+\.[\w-]+\.[\w-]+|(?<!\d)1[3-9]\d{9}(?!\d)", "[隐藏]", text)
    match = SECRET.search(text)
    if match:
        text = text[:match.start()] + "[敏感字段已隐藏]"
    return text[:400]


def credentials(url, compose_auth):
    """从环境或本仓库显式指定的本地开发配置读取凭据，不输出凭据。"""
    token = os.getenv("GRAFANA_TOKEN")
    user, password = os.getenv("GRAFANA_USER"), os.getenv("GRAFANA_PASSWORD")
    if compose_auth:
        if url != LOCAL or token or user or password:
            raise ValueError("--compose-auth 仅适用于本机默认地址且未配置其他认证时")
        config = (ROOT / "deploy/docker-compose/docker-compose.grafana.yml").read_text()
        values = dict(re.findall(r"(?m)^ +GF_SECURITY_ADMIN_(USER|PASSWORD):[ \t]*([^\n#]+)", config))
        user, password = (values.get(key, "").strip().strip("\"'") for key in ("USER", "PASSWORD"))
        if not user or not password or "$" in user + password:
            raise ValueError("无法读取本地开发凭据，请设置 Grafana 认证环境变量")
    if token:
        return {"Authorization": "Bearer " + token}
    if user or password:
        if not user or not password:
            raise ValueError("GRAFANA_USER 和 GRAFANA_PASSWORD 必须同时设置")
        encoded = base64.b64encode(f"{user}:{password}".encode()).decode()
        return {"Authorization": "Basic " + encoded}
    return {}


def query_range(endpoint, headers, query, start, end, limit):
    """对固定的只读代理路径发起 GET，不转发重定向，不暴露错误响应体。"""
    conn_type = http.client.HTTPSConnection if endpoint.scheme == "https" else http.client.HTTPConnection
    conn = conn_type(endpoint.hostname, endpoint.port, timeout=10)
    params = urlencode(dict(query=query, start=start, end=end, direction="backward", limit=limit))
    path = endpoint.path.rstrip("/") + "/api/datasources/proxy/uid/loki/loki/api/v1/query_range"
    try:
        conn.request("GET", path + "?" + params, headers=headers)
        response = conn.getresponse()
        if response.status != 200:
            raise RuntimeError(f"Grafana HTTP {response.status}")
        payload = json.loads(response.read(8 * 1024 * 1024))
        data = payload["data"]
        if payload["status"] != "success" or data["resultType"] != "streams" or not isinstance(data["result"], list):
            raise RuntimeError("Loki 未返回有效日志流")
        if payload.get("warnings") or data.get("warnings"):
            raise RuntimeError("Loki 返回查询警告，结果可能不完整，请缩短时间窗口复查")
        return data["result"]
    finally:
        conn.close()


def evidence(line):
    """从 JSON 或 go-zero 文本提取定位所需的字段，忽略请求体等扩展字段。"""
    line = ANSI.sub("", line)
    try:
        obj = json.loads(line)
    except json.JSONDecodeError:
        obj = {}
    if not isinstance(obj, dict):
        obj = {}
    content = next((obj[k] for k in ("content", "message", "msg", "error") if obj.get(k)), None)
    if obj and not isinstance(content, str):
        content = "[结构化记录，无可展示的文本消息]"
    message = content or re.sub(r"^\d{4}-\d\d-\d\dT\S+\s+", "", line)
    # 仅保留简短状态码，避免整段 JSON 的请求头或参数进入诊断结果。
    codes = {k: str(obj[k]) for k in ("status", "status_code", "code", "grpc_code")
             if k in obj and re.fullmatch(r"(?:[0-9]{1,9}|[A-Za-z_]{1,32})", str(obj[k]))}
    level = re.search(r"(?i)\b(error|panic|fatal|critical|severe|warn|info|debug)\b", line)
    caller = re.search(r"([\w./-]+\.go:\d+)", line)
    trace = re.search(r'(?i)\btrace(?:_?id)?["\s:=]+([a-f0-9]{16,32})\b', line)
    if not obj:
        message = re.sub(r"(?i)\b(?:trace|span)(?:_?id)?[=:]\S+", "", message)
    return {
        "level": redact(obj.get("level") or (level[1] if level else "unknown"))[:16],
        "caller": caller[1][-100:] if caller else None,
        "trace": trace[1] if trace else None,
        "message": redact(message),
        **codes,
    }


def summarize(streams, service, limit, trace):
    """仅统计观察到的日志行，归并重复样本，不推算请求总量。"""
    events = []
    for stream in streams:
        if stream["stream"].get("service") != service:
            raise RuntimeError("结果项目标签与查询范围不一致")
        for entry in stream["values"]:
            events.append((int(entry[0]), evidence(entry[1])))
    groups = {}
    for ns, item in sorted(events, key=lambda e: e[0]):
        # 保留 HTTP 状态、RPC 错误码和调用位置，忽略常见的动态标识。
        signature = re.sub(r"(?i)\b[\da-f-]{12,}\b|\b\d{6,}\b", "#", item["message"])
        key = (item["level"], item["caller"], signature,
               *(item.get(k) for k in ("status", "status_code", "code", "grpc_code"))) if not trace else len(groups)
        when = datetime.fromtimestamp(ns // 10**9, timezone.utc).isoformat()
        group = groups.setdefault(key, {"first": when, "lines": 0})
        group.update(last=when, sample=item)
        group["lines"] += 1
    return {"state": "trace" if trace else "candidates", "lines": len(events),
            "possibly_truncated": len(events) >= limit, "groups": list(groups.values())}


def review(service, fetch, limit, trace):
    """按 service 精确过滤，零匹配时另取一条日志验证数据覆盖。"""
    selector = '{service="' + service + '"}'
    pattern = r"(?i)\b" + trace + r"\b" if trace else SIGNALS
    query = selector + " |~ " + json.dumps(pattern, ensure_ascii=False)
    result = summarize(fetch(query, limit), service, limit, trace)
    if not result["lines"]:
        probe = summarize(fetch(selector, 1), service, 1, None)
        result["state"] = "no_match" if probe["lines"] else "no_logs"
    return result


def projects(names):
    """默认选择当前仓库全部应用，显式 current 仅从工作目录推导。"""
    apps = ROOT / "apps"
    known = sorted(p.name for p in apps.iterdir() if (p / "internal").is_dir()
                   and re.fullmatch(r"[A-Za-z0-9_-]+", p.name))
    if not known:
        raise ValueError("未发现 apps 下的项目")
    if not names or names == ["all"]:
        return known
    chosen = []
    for name in names:
        if name == "current":
            name = next((p for p in known if (apps / p) in (Path.cwd(), *Path.cwd().parents)), "")
        name = name.removeprefix("apps/").rstrip("/")
        if name not in known:
            raise ValueError("无法确定指定项目。可选项目为 " + ", ".join(known))
        if name not in chosen:
            chosen.append(name)
    return chosen


def timestamp(text):
    """将带时区的 ISO 时间转为 UTC，避免猜测本地时区。"""
    dt = datetime.fromisoformat(text.replace("Z", "+00:00"))
    if not dt.tzinfo:
        raise ValueError("绝对时间需包含时区，例如 +08:00 或 Z")
    return dt.astimezone(timezone.utc)


def main():
    """输出 JSON 报告，任一项目查询失败时返回非零状态码并保留其他结果。"""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--project", action="append", help="项目目录名，可重复，默认 all，支持 current")
    window = parser.add_mutually_exclusive_group()
    window.add_argument("--since", default="1h", help="最近时长，例如 30m、1h、2d")
    window.add_argument("--start", help="带时区的起点")
    parser.add_argument("--end", help="带时区的终点，默认现在")
    parser.add_argument("--limit", type=int, default=200, help="每项目最大行数，1 至 1000")
    parser.add_argument("--trace", help="精确指定 16 或 32 位十六进制 trace，查询上下文")
    parser.add_argument("--compose-auth", action="store_true", help="使用仓库本机开发 Compose 凭据")
    args = parser.parse_args()
    try:
        services = projects(args.project)
        end = timestamp(args.end) if args.end else datetime.now(timezone.utc)
        duration = re.fullmatch(r"([1-9]\d{0,5})([mhd])", args.since)
        if not duration or not 1 <= args.limit <= 1000:
            raise ValueError("时长或每项目行数无效")
        start = timestamp(args.start) if args.start else end - timedelta(
            minutes=int(duration[1]) * {"m": 1, "h": 60, "d": 1440}[duration[2]])
        if start >= end:
            raise ValueError("起点必须早于终点")
        if args.trace is not None and not re.fullmatch(r"(?:[a-fA-F0-9]{16}){1,2}", args.trace):
            raise ValueError("trace 必须为 16 或 32 位十六进制")
        url = os.environ.get("GRAFANA_URL", LOCAL).rstrip("/")
        endpoint = urlsplit(url)
        if (not endpoint.hostname or endpoint.username is not None or endpoint.query or endpoint.fragment
                or not (endpoint.scheme == "https" or (endpoint.scheme == "http" and
                        endpoint.hostname in ("127.0.0.1", "localhost", "::1")))):
            raise ValueError("仅支持 HTTPS 或本机回环 HTTP，地址不能含凭据或参数")
        headers = credentials(url, args.compose_auth)
    except (OSError, ValueError, OverflowError) as exc:
        parser.error(str(exc))

    def fetch(query, limit):
        return query_range(endpoint, headers, query, start.isoformat(), end.isoformat(), limit)

    report = {"start": start.isoformat(), "end": end.isoformat(), "limit_per_service": args.limit,
              "services": {}}
    failed = False
    for name in services:
        try:
            result = review(name, fetch, args.limit, args.trace)
        except (OSError, http.client.HTTPException, RuntimeError, ValueError, KeyError,
                TypeError, AttributeError, IndexError, OverflowError) as exc:
            failed = True
            result = {"state": "query_failed", "error": str(exc) if isinstance(exc, RuntimeError)
                      else type(exc).__name__}
        report["services"][name] = result
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return int(failed)


if __name__ == "__main__":
    sys.exit(main())
