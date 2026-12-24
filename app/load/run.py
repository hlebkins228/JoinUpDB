import argparse
import csv
import json
import os
import subprocess
import time
from datetime import datetime
from pathlib import Path
from statistics import mean
from urllib.parse import urlencode

ROOT = Path(__file__).resolve().parent
OUTPUT = ROOT.parent / "test-report/lab6"
COMPOSE = ["docker", "compose", "-f", str(ROOT / "compose.yaml")]
MODES = {"base": (False, False), "trace": (True, False),
         "debug": (False, True), "both": (True, True)}


def compose(*args, **kwargs):
    subprocess.run([*COMPOSE, *args], check=True, **kwargs)


def sql(script, *args):
    compose("exec", "-T", "db", "psql", "-U", "postgres", "-d", "joinup_test",
            "-v", "ON_ERROR_STOP=1", *args, input=script, text=True)


def report(path):
    sql(path.read_text(), "-1", "-c", "TRUNCATE measurements",
        "-c", "COPY measurements FROM STDIN CSV HEADER")
    print("http://localhost:3030/d/joinup-lab6/report", flush=True)


def profiles(smoke):
    normal, peak = (3, 8) if smoke else (6, 96)
    levels = [normal, 5, peak] if smoke else [normal, 17, 28, 51, peak]
    yield "ramp", 0, [(n, 2 if smoke else 10) for n in levels]
    yield "stress", 0, [(n, 2 if smoke else 20) for n in (normal, peak, normal)]
    for errors in (0, 10, 20):
        yield f"steady-{errors}", errors, [(normal, 6 if smoke else 60)]


def fetch(url, **params):
    # В WSL localhost может вести к другому Docker Engine.
    response = subprocess.check_output([
        *COMPOSE, "exec", "-T", "app", "curl", "-fsS", "--max-time", "15",
        url + "?" + urlencode(params),
    ])
    return json.loads(response)["data"]


def measure(start, end):
    # Захватываем исходное значение счётчика CPU перед первым запросом.
    duration = int((end - start) * 1000) + 1000
    query = '{__name__=~"process_cpu_seconds_total|process_resident_memory_bytes"}'
    data = fetch("http://prometheus:9090/api/v1/query", time=end,
                 query=f"{query}[{duration}ms]")
    samples = {}
    for series in data["result"]:
        metric = series["metric"]
        samples[metric["job"], metric["__name__"]] = [float(v) for _, v in series["values"]]
    for name in ("app", "prometheus", "grafana", "jaeger"):
        cpu = samples[name, "process_cpu_seconds_total"]
        ram = samples[name, "process_resident_memory_bytes"]
        if len(cpu) < 2 or cpu[-1] < cpu[0]:
            raise RuntimeError(f"Недостаточно данных CPU для {name}")
        yield name, cpu[-1] - cpu[0], mean(ram) / 2**20, max(ram) / 2**20


def run_profile(mode, profile, errors, stages, writer):
    print(mode, profile, flush=True)
    env = dict(os.environ, STAGES=json.dumps([dict(users=n, seconds=s) for n, s in stages]),
               ERROR_PERCENT=str(errors))
    requests = failures = 0
    start = None
    with subprocess.Popen([*COMPOSE, "run", "--rm", "--no-deps", "-T", "k6"],
                          env=env, stdout=subprocess.PIPE, text=True) as process:
        for line in process.stdout:
            if not line.startswith("{"):
                print(line.strip())
                continue
            point = json.loads(line)
            if point["type"] == "Point" and point["metric"] == "journey_http_ms":
                if start is None:
                    start = int(point["data"]["tags"]["origin"]) / 1000
                last_request = point["data"]["time"]
                requests += 1
                failures += point["data"]["tags"]["outcome"] == "failure"
    if process.returncode or not requests or failures:
        raise RuntimeError(f"k6: {requests} запросов, {failures} ошибок, код {process.returncode}")
    # Обе границы берём из k6, включая первый замер Prometheus после последнего запроса.
    end = datetime.fromisoformat(last_request.replace("Z", "+00:00")).timestamp() + 1
    time.sleep(1.2)
    for name, cpu, avg, peak in measure(start, end):
        writer.writerow([profile, mode, name, requests, round(cpu, 4), round(avg, 3), round(peak, 3)])
    if MODES[mode][0]:
        traces = fetch("http://jaeger:16686/api/traces", service="joinup",
                       start=int(start * 1e6), end=int(end * 1e6), limit=30)
        if not traces:
            raise RuntimeError("Jaeger не вернул трассировки")
        (OUTPUT / f"{mode}-{profile}.json").write_text(json.dumps({"data": traces}, indent=2))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("mode", choices=["smoke", "full", "report"])
    parser.add_argument("csv", type=Path, nargs="?", default=OUTPUT / "resources.csv")
    args = parser.parse_args()
    if args.mode == "report":
        compose("up", "-d", "--wait", "grafana")
        report(args.csv)
        return
    binary = OUTPUT / "bin"
    binary.mkdir(parents=True, exist_ok=True)
    subprocess.run(["go", "build", "-o", str(binary), "./cmd/server", "./cmd/migrations"],
                   cwd=ROOT.parent, env=dict(os.environ, CGO_ENABLED="0", GOOS="linux"), check=True)
    compose("pull", "--policy", "missing", "k6")
    compose("up", "-d", "--wait", "grafana", "prometheus", "jaeger")
    with (OUTPUT / "resources.csv").open("w", newline="") as file:
        writer = csv.writer(file, lineterminator="\n")
        writer.writerow(["scenario", "mode", "component", "requests", "cpu_s", "avg_mib", "peak_mib"])
        for mode, (tracing, debug) in MODES.items():
            env = dict(os.environ, TRACING=str(tracing).lower(), DEBUG_LOGGING=str(debug).lower())
            compose("up", "-d", "--wait", "--force-recreate", "--no-deps", "app", env=env)
            if mode == "base":
                sql((ROOT / "seed.sql").read_text().replace(":accounts", "96"))
            for profile, errors, stages in profiles(args.mode == "smoke"):
                run_profile(mode, profile, errors, stages, writer)
                file.flush()
    report(OUTPUT / "resources.csv")


if __name__ == "__main__":
    main()
