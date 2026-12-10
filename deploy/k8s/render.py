#!/usr/bin/env python3
"""Prepare a temporary Kustomize overlay for the application release."""

import json
import os
from pathlib import Path
import re
import shutil
import sys


def write_json(path, data):
    path.write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")


def credential(name, min_length):
    value = os.environ.get(name, "")
    if len(value) < min_length or not re.fullmatch(r"[a-zA-Z0-9_-]+", value):
        raise SystemExit(f"{name} must contain at least {min_length} URL-safe characters")
    return value


def application_configs(work, mysql_password, redis_password):
    configs = []
    trace_endpoint = os.environ.get("OTLP_GRPC_ENDPOINT")
    for app, port in (("client", 9002), ("admin", 9001), ("sys", 18080),
                      ("job", None), ("scheduler", None)):
        config = {
            "Name": {"client": "client-api", "admin": "admin-api", "sys": "sys.rpc"}.get(app, app),
            "Log": {"Mode": "console"},
            "Cache": [{"Host": "redis:6379", "Pass": redis_password}],
        }
        if trace_endpoint:
            config["Telemetry"] = {
                "Name": app, "Endpoint": trace_endpoint, "Batcher": "otlpgrpc", "Sampler": 1.0,
            }
        if app != "scheduler":
            config["DB"] = {
                "DataSource": f"microservice:{mysql_password}@tcp(mysql:3306)/microservice"
                              "?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai",
            }
        if app in ("client", "admin", "job"):
            config["SysRPC"] = {"Endpoints": ["sys:18080"], "NonBlock": True}
        if app in ("client", "admin"):
            config.update(Host="0.0.0.0", Port=port)
            if app == "client":
                config["Prometheus"] = {"Host": "0.0.0.0", "Port": 9101, "Path": "/metrics"}
            config["Auth"] = {"AccessSecret": credential(f"{app.upper()}_JWT_SECRET", 32),
                              "AccessExpire": 86400}
        if app == "sys":
            config["ListenOn"] = f"0.0.0.0:{port}"
        filename = f"{app}.json"
        write_json(work / filename, config)
        configs.append({"name": f"{app}-config", "files": [filename]})
    return configs


def main():
    work = Path(sys.argv[1])
    image, tag = sys.argv[2].rsplit(":", 1)
    namespace = sys.argv[3]
    deploy = Path(__file__).resolve().parent
    atlas = deploy.parents[1] / "atlas"
    mysql_password = credential("MYSQL_PASSWORD", 24)
    mysql_root_password = credential("MYSQL_ROOT_PASSWORD", 24)
    redis_password = credential("REDIS_PASSWORD", 24)

    shutil.copytree(deploy / "base", work / "base")
    schema = (atlas / "schema.sql").read_text(encoding="utf-8")
    parts = [
        (atlas / match[1]).read_text(encoding="utf-8")
        for match in re.finditer(r"^-- atlas:import\s+(tables/\S+)\s*$", schema, re.MULTILINE)
    ]
    if not parts:
        raise SystemExit("No imported table definitions found in atlas/schema.sql")
    (work / "schema.sql").write_text("\n".join(parts), encoding="utf-8")
    (work / "mysql.env").write_text(
        f"MYSQL_ROOT_PASSWORD={mysql_root_password}\nMYSQL_PASSWORD={mysql_password}\n",
        encoding="utf-8",
    )
    (work / "redis.env").write_text(f"REDIS_PASSWORD={redis_password}\n", encoding="utf-8")
    (work / "redis.conf").write_text(
        "bind 0.0.0.0\ndir /data\nappendonly yes\n"
        f"requirepass {redis_password}\n",
        encoding="utf-8",
    )

    write_json(work / "kustomization.yaml", {
        "apiVersion": "kustomize.config.k8s.io/v1beta1",
        "kind": "Kustomization",
        "namespace": namespace,
        "resources": ["base"],
        "images": [{"name": "microservice-app", "newName": image, "newTag": tag}],
        "configMapGenerator": [{"name": "mysql-bootstrap", "files": ["schema.sql"]}],
        "secretGenerator": [
            {"name": "mysql-credentials", "envs": ["mysql.env"]},
            {"name": "redis-credentials", "envs": ["redis.env"], "files": ["redis.conf"]},
            *application_configs(work, mysql_password, redis_password),
        ],
    })


if __name__ == "__main__":
    main()
