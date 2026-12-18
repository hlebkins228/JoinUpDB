import csv
import http.client
import json
import socket
import time
from datetime import datetime


class DockerConnection(http.client.HTTPConnection):
    def __init__(self, path):
        super().__init__("localhost", timeout=10)
        self.path = path

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX)
        self.sock.settimeout(self.timeout)
        self.sock.connect(self.path)


def counters(socket_path, api_version, container):
    connection = DockerConnection(socket_path)
    try:
        path = f"/v{api_version}/containers/{container}/stats?stream=false&one-shot=true"
        connection.request("GET", path)
        response = connection.getresponse()
        if response.status != 200:
            raise RuntimeError(f"Docker stats: {response.status} {response.read()!r}")
        data = json.load(response)
    finally:
        connection.close()
    memory = data["memory_stats"]
    cache = memory["stats"].get("inactive_file", memory["stats"].get("total_inactive_file", 0))
    disk = data["blkio_stats"].get("io_service_bytes_recursive") or []
    def io_bytes(operation):
        return sum(item["value"] for item in disk if item["op"].lower() == operation)
    return (datetime.fromisoformat(data["read"].replace("Z", "+00:00")),
            data["cpu_stats"]["cpu_usage"]["total_usage"], memory["usage"] - cache,
            io_bytes("read"), io_bytes("write"))


def sample(path, api_version, containers, run_id, output, stop):
    previous = {}
    rows = csv.writer(output)
    while not stop.is_set():
        tick = time.monotonic()
        for component, container in containers.items():
            point = counters(path, api_version, container)
            at, cpu, ram, read, write = point
            if component in previous:
                old_at, old_cpu, _, old_read, old_write = previous[component]
                dt = (at - old_at).total_seconds()
                if dt > 0:
                    rows.writerow((run_id, at, component, (cpu - old_cpu) / dt / 1e7,
                                   ram, (read - old_read) / dt, (write - old_write) / dt))
            previous[component] = point
        stop.wait(max(0, 1 - (time.monotonic() - tick)))
