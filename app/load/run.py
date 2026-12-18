import argparse
import csv
import json
import os
import shutil
import subprocess
import sys
import tempfile
import threading
import uuid
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timezone
from pathlib import Path

from resources import sample

ROOT = Path(__file__).resolve().parent
REPORT = ["docker", "compose", "-f", str(ROOT / "report-compose.yaml")]
APP_IMAGE = "joinup-test-app:local"


def output(*args):
    return subprocess.check_output(args, text=True).strip()


def cpu_layout():
    available = os.sched_getaffinity(0)
    cores = {}
    for row in output("lscpu", "-p=CPU,CORE,SOCKET").splitlines():
        if row.startswith("#"):
            continue
        cpu, core, package = map(int, row.split(","))
        if cpu in available:
            cores.setdefault((package, core), cpu)
    ids = list(cores.values())
    if len(ids) < 3:
        sys.exit("Нужны три физических ядра для стенда, генератора и мониторинга.")
    app, load, monitor = ids[:3]
    db = ids[3] if len(ids) >= 4 else app
    os.environ.update(APP_CPU=str(app), DB_CPU=str(db), LOAD_CPU=str(load), MONITOR_CPU=str(monitor))
    os.sched_setaffinity(0, {monitor})
    return f"app={app}, db={db}, k6={load}, monitoring={monitor}"


def profiles(mode, normal, peak):
    smoke = mode == "smoke"
    levels = [normal, (normal + peak) // 2, peak] if smoke else [
        normal, normal + (peak - normal) // 8, normal + (peak - normal) // 4,
        normal + (peak - normal) // 2, peak]
    yield "ramp", 0, [(f"step-{i+1}", users, 4 if smoke else 60) for i, users in enumerate(levels)]
    yield "stress", 0, [("baseline", normal, 4 if smoke else 60),
                        ("peak", peak, 5 if smoke else 90),
                        ("recovery", normal, 5 if smoke else 120)]
    for errors in [0, 10, 20]:
        yield f"steady-{errors}", errors, [("steady", normal, 12 if smoke else 900)]


def psql(compose, service, user, db, *extra, **kwargs):
    return subprocess.run([*compose, "exec", "-T", service, "psql", "-X", "-v",
                           "ON_ERROR_STOP=1", "-U", user, "-d", db, *extra], check=True, **kwargs)


def csv_copy(script, table, rows):
    script.write(f"COPY {table} FROM STDIN WITH (FORMAT csv);\n")
    if hasattr(rows, "read"):
        rows.seek(0)
        shutil.copyfileobj(rows, script)
    else:
        csv.writer(script).writerows(rows)
    script.write("\\.\n")


def collect(compose, run_id, requests):
    origin = None
    counts = {}
    writer = csv.writer(requests)
    with subprocess.Popen([*compose, "run", "-T", "--rm", "--no-deps", "k6"],
                          stdout=subprocess.PIPE, text=True) as process:
        for line in process.stdout:
            if not line.startswith("{"):
                if line.strip():
                    print(line.rstrip(), file=sys.stderr)
                continue
            record = json.loads(line)
            if record["type"] != "Point" or record["metric"] != "journey_http_ms":
                continue
            point = record["data"]
            tags = point["tags"]
            if origin is None:
                origin = datetime.fromtimestamp(int(tags["origin"]) / 1000, timezone.utc)
            writer.writerow([run_id, point["time"], tags["operation"], point["value"],
                             tags["status"], tags["injected"], tags["outcome"]])
            key = (tags["operation"], tags["outcome"])
            counts[key] = counts.get(key, 0) + 1
        if process.wait() != 0:
            raise RuntimeError("k6 завершился с ошибкой")
    if origin is None:
        raise RuntimeError("k6 не записал измерения")
    return origin, counts


def run_profile(suite, profile, errors, stages, args, layout, image_id, socket_path, api_version):
    run_id = suite + "-" + profile
    project = "joinup-" + run_id
    run_image = "joinup-load-app:" + run_id
    os.environ.update(RUN_IMAGE=run_image, ERROR_PERCENT=str(errors),
                      STAGES=json.dumps([dict(users=n, seconds=s) for _, n, s in stages]))
    compose = ["docker", "compose", "-f", str(ROOT / "compose.yaml"), "-p", project]
    print(f"\n{run_id}: {stages}", flush=True)
    subprocess.run(["docker", "tag", image_id, run_image], check=True)
    try:
        subprocess.run([*compose, "up", "-d", "--wait", "--no-build", "db", "app"], check=True)
        with (ROOT / "seed.sql").open() as seed:
            psql(compose, "db", "postgres", "joinup_test", "-v", f"accounts={args.peak}", stdin=seed)
        containers = {name: output(*compose, "ps", "-q", name) for name in ["app", "db"]}
        with tempfile.TemporaryFile("w+") as requests, tempfile.TemporaryFile("w+") as resources:
            stop = threading.Event()
            with ThreadPoolExecutor(max_workers=1) as pool:
                monitor = pool.submit(sample, socket_path, api_version, containers, run_id, resources, stop)
                try:
                    origin, counts = collect(compose, run_id, requests)
                finally:
                    stop.set()
                monitor.result()
            if resources.tell() == 0:
                raise RuntimeError("Docker не вернул измерения ресурсов")
            phases = []
            duration = 0
            for name, users, seconds in stages:
                phases.append([run_id, name, duration, duration + seconds, users])
                duration += seconds
            with tempfile.TemporaryFile("w+") as script:
                script.write("BEGIN;\n")
                csv_copy(script, "run", [[run_id, suite, profile, args.mode, origin,
                                         duration, errors, layout, image_id]])
                csv_copy(script, "phase", phases)
                csv_copy(script, "request", requests)
                csv_copy(script, "resource", resources)
                script.write("COMMIT;\n")
                script.seek(0)
                psql(REPORT, "metrics", "metrics", "loadreport", stdin=script)
        start = int(origin.timestamp() * 1000)
        port = os.environ.get("GRAFANA_PORT", "3030")
        print(f"http://localhost:{port}/d/joinup-load/load?var-run={run_id}"
              f"&from={start}&to={start + duration * 1000}", flush=True)
        if args.mode == "smoke":
            required = [(op, "ok") for op in ["login", "search", "detail"]]
            if errors:
                required.append(("detail", "expected"))
            if not all(counts.get(key) for key in required) or any(
                    outcome == "failure" for _, outcome in counts):
                raise RuntimeError(f"Короткая проверка сценария: {counts}")
    finally:
        try:
            subprocess.run([*compose, "down", "--volumes", "--remove-orphans"], check=True)
        finally:
            subprocess.run(["docker", "image", "rm", run_image], check=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("mode", choices=["smoke", "full"])
    parser.add_argument("--normal", type=int)
    parser.add_argument("--peak", type=int)
    args = parser.parse_args()
    if args.normal is None:
        args.normal = 3 if args.mode == "smoke" else 6
    if args.peak is None:
        args.peak = 8 if args.mode == "smoke" else 96
    if not 0 < args.normal < args.peak:
        parser.error("Требуется 0 < normal < peak")
    layout = cpu_layout()
    endpoint = os.environ.get("DOCKER_HOST") or output(
        "docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
    if not endpoint.startswith("unix://"):
        sys.exit("Нужен локальный Docker Engine с Unix-сокетом для чтения статистики.")
    api_version = output("docker", "version", "--format", "{{.Server.APIVersion}}")
    image_id = output("docker", "image", "inspect", APP_IMAGE, "--format", "{{.Id}}")
    subprocess.run([*REPORT, "up", "-d", "--wait"], check=True)
    with (ROOT / "report.sql").open() as schema:
        psql(REPORT, "metrics", "metrics", "loadreport", stdin=schema)
    suite = datetime.now(timezone.utc).strftime("%Y%m%d-%H%M%S") + "-" + uuid.uuid4().hex[:6]
    for profile, errors, stages in profiles(args.mode, args.normal, args.peak):
        run_profile(suite, profile, errors, stages, args, layout, image_id,
                    endpoint.removeprefix("unix://"), api_version)


if __name__ == "__main__":
    main()
