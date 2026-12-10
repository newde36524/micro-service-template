import json
import os
import subprocess
from pathlib import Path

repo = Path(__file__).resolve().parents[3]
k = [os.environ.get("KUBECTL", "kubectl")]
def run(*args, **kwargs):
    return subprocess.run(k + list(args), check=True, text=True, **kwargs)
def resource(api, kind, name, **fields):
    return dict(apiVersion=api, kind=kind, metadata=dict(name=name, namespace="observability"), **fields)
def apply(items):
    run("apply", "--server-side", "--field-manager=observability-deploy", "-f", "-",
        input=json.dumps(dict(apiVersion="v1", kind="List", items=items)))
def volume_mount(name, path, readonly=False):
    return dict(name=name, mountPath=path, readOnly=readonly)
def workload(name, kind, config, container, volumes, **pod):
    labels = {"app": name}
    return resource("apps/v1", kind, name, spec=dict(
        selector=dict(matchLabels=labels),
        template=dict(metadata=dict(labels=labels), spec=dict(
            automountServiceAccountToken=False, containers=[container], volumes=volumes,
            securityContext=dict(seccompProfile=dict(type="RuntimeDefault")), **pod)),
        **config))

items = []
for name, version, port, storage, args in (
    ("tempo", "2.9.0", 3200, "/var/tempo", ["-config.file=/config/config.yaml"]),
    ("loki", "3.5.8", 3100, "/loki", ["-config.file=/config/config.yaml"]),
):
    config = (repo / f"deploy/docker-compose/grafana/{name}.yaml").read_text()
    if name == "loki":
        config += "\nlimits_config:\n  retention_period: 48h\n\ncompactor:\n  working_directory: /loki/compactor\n  retention_enabled: true\n  delete_request_store: filesystem\n"
    items.append(resource("v1", "ConfigMap", name, data={"config.yaml": config}))
    ports = [dict(name="http", port=port)]
    if name == "tempo":
        ports.append(dict(name="otlp-grpc", port=4317))
    items.append(resource("v1", "Service", name, spec=dict(selector={"app": name}, ports=ports)))
    container = dict(name=name, image=f"docker.io/grafana/{name}:{version}", imagePullPolicy="IfNotPresent",
        args=args, ports=[dict(name=p["name"], containerPort=p["port"]) for p in ports],
        readinessProbe=dict(httpGet=dict(path="/ready", port="http"), periodSeconds=5),
        resources=dict(requests=dict(cpu="50m", memory="128Mi")),
        securityContext=dict(runAsUser=10001, runAsGroup=10001, allowPrivilegeEscalation=False),
        volumeMounts=[volume_mount("data", storage), volume_mount("config", "/config", True)])
    settings = dict(serviceName=name, replicas=1, volumeClaimTemplates=[
        dict(metadata=dict(name="data"), spec=dict(storageClassName="local-path",
            accessModes=["ReadWriteOnce"], resources=dict(requests=dict(storage="4Gi"))))])
    obj = workload(name, "StatefulSet", settings, container, [dict(name="config", configMap=dict(name=name))],
        nodeSelector={"kubernetes.io/hostname": "ms-server"})
    obj["spec"]["template"]["spec"]["securityContext"]["fsGroup"] = 10001
    items.append(obj)

alloy = (repo / "deploy/k8s/observability/alloy.config").read_text()
items.append(resource("v1", "ConfigMap", "alloy", data={"config.alloy": alloy}))
container = dict(name="alloy", image="docker.io/grafana/alloy:v1.12.0", imagePullPolicy="IfNotPresent",
    args=["run", "--server.http.listen-addr=0.0.0.0:12345", "--storage.path=/var/lib/alloy", "/etc/alloy/config.alloy"],
    env=[dict(name="NODE_NAME", valueFrom=dict(fieldRef=dict(fieldPath="spec.nodeName")))],
    readinessProbe=dict(httpGet=dict(path="/-/ready", port=12345), periodSeconds=5),
    securityContext=dict(runAsUser=0, allowPrivilegeEscalation=False, capabilities=dict(drop=["ALL"])),
    resources=dict(requests=dict(cpu="50m", memory="64Mi")),
    volumeMounts=[volume_mount("config", "/etc/alloy", True), volume_mount("logs", "/var/log/pods", True),
                   volume_mount("positions", "/var/lib/alloy")])
items.append(workload("alloy", "DaemonSet", {}, container, [
    dict(name="config", configMap=dict(name="alloy")),
    dict(name="logs", hostPath=dict(path="/var/log/pods", type="Directory")),
    dict(name="positions", hostPath=dict(path="/var/lib/alloy-microservice", type="DirectoryOrCreate"))]))
apply(items)
for target in ("statefulset/tempo", "statefulset/loki", "daemonset/alloy"):
    run("-n", "observability", "rollout", "status", target, "--timeout=180s")

config = json.loads(run("-n", "observability", "get", "configmap", "grafana", "-o", "json", capture_output=True).stdout)
original = config["data"]["datasources.yaml"]
datasources = original.split("  - name: Tempo\n")[0].rstrip() + """
  - name: Tempo
    uid: tempo
    type: tempo
    access: proxy
    url: http://tempo:3200
    editable: false
  - name: Loki
    uid: loki
    type: loki
    access: proxy
    url: http://loki:3100
    editable: false
    jsonData:
      derivedFields:
        - name: TraceID
          matcherRegex: '"trace":"([a-f0-9]{32})"'
          datasourceUid: tempo
          url: '$${__value.raw}'
"""
if original != datasources:
    apply([resource("v1", "ConfigMap", "grafana", data={"datasources.yaml": datasources})])
    run("-n", "observability", "rollout", "restart", "statefulset/grafana")
run("-n", "observability", "rollout", "status", "statefulset/grafana", "--timeout=180s")
