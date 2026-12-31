#!/usr/bin/env python3
"""Read position and version on a stationary CG-5 through SkyPortal."""

import argparse
import csv
from datetime import datetime, timezone
import json
import math
import statistics
from pathlib import Path
import socket
import time

ENDPOINT = ("1.2.3.4", 2000)
AXES = {"RA": 0x10, "DEC": 0x11}
COMMANDS = {"position": (0x01, 3), "version": (0xFE, 2)}
BUCKETS_MS = (100, 300, 400, 800, 1500, 3000)


def stamp():
    return datetime.now(timezone.utc).isoformat(timespec="milliseconds")


def query(conn, axis, kind, timeout_ms, row):
    address = AXES[axis]
    command, size = COMMANDS[kind]
    body = bytes((3, 0x20, address, command))
    request = b"\x3b" + body + bytes((-sum(body) & 255,))
    buffer = bytearray()
    start = time.monotonic()
    deadline = start + timeout_ms / 1000
    row.update(axis=axis, kind=kind, txAt=stamp(), tx=request.hex(), chunks=[])
    try:
        conn.settimeout(timeout_ms / 1000)
        conn.sendall(request)
        for phase in ("echo", "rx"):
            while len(buffer) < 2 or len(buffer) < 3 + buffer[1]:
                remaining = deadline - time.monotonic()
                if remaining <= 0:
                    raise TimeoutError("reply deadline")
                conn.settimeout(remaining)
                chunk = conn.recv(256)
                if not chunk:
                    raise ConnectionError("peer closed")
                received = stamp()
                elapsed = (time.monotonic() - start) * 1000
                row["chunks"].append({"at": received, "elapsedMs": elapsed, "hex": chunk.hex()})
                buffer.extend(chunk)
                if len(buffer) >= 2 and (buffer[0] != 0x3B or not 3 <= buffer[1] <= 32):
                    raise ValueError("invalid AUX header")
            if buffer[0] != 0x3B or not 3 <= buffer[1] <= 32:
                raise ValueError("invalid AUX header")
            length = buffer[1] + 3
            frame = bytes(buffer[:length])
            del buffer[:length]
            row[phase] = frame.hex()
            row[phase + "At"] = received
            if sum(frame[1:]) & 255:
                raise ValueError("bad AUX checksum")
            if phase == "echo":
                if frame != request:
                    raise ValueError("unexpected echo")
                row["echoDelayMs"] = elapsed
            elif frame[2:5] != bytes((address, 0x20, command)) or frame[1] != size + 3:
                raise ValueError("unexpected reply")
        if buffer:
            raise ValueError("unexpected trailing bytes")
        row["rttMs"] = elapsed
        row["status"] = "late" if elapsed > 400 else "ok"
        row["timeout"] = False
        if kind == "position":
            row["count"] = int.from_bytes(frame[5:-1], "big")
        else:
            row["version"] = f"{frame[5]}.{frame[6]:02d}"
    except TimeoutError as exc:
        row.update(status="timeout", timeout=True, readError=str(exc))
    except (OSError, ValueError) as exc:
        row.update(status="invalid" if isinstance(exc, ValueError) else "tcp_error",
                   timeout=False, readError=str(exc))
    except KeyboardInterrupt:
        row.update(status="cancelled", timeout=False)
        raise
    finally:
        row["remainingHex"] = buffer.hex()
        row["elapsedMs"] = (time.monotonic() - start) * 1000


def run(conn, args, report):
    axes = tuple(AXES) if args.axes == "both" else (args.axes,)
    baseline = {}
    last_tx = None
    if args.version:
        for axis in axes:
            row = {}
            report["rows"].append(row)
            query(conn, axis, "version", args.timeout_ms, row)
            if row["status"] not in ("ok", "late"):
                return row["status"]
    for number in range(1, args.rounds + 1):
        start = time.monotonic()
        for axis in axes:
            now = time.monotonic()
            row = {"round": number, "actualIntervalMs": (now - last_tx) * 1000 if last_tx else None}
            last_tx = now
            report["rows"].append(row)
            query(conn, axis, "position", args.timeout_ms, row)
            if row["status"] not in ("ok", "late"):
                return row["status"]
            count = row["count"]
            initial = baseline.setdefault(axis, count)
            row["deltaCounts"] = ((count - initial + (1 << 23)) & 0xFFFFFF) - (1 << 23)
            if row["deltaCounts"]:
                return "encoder_motion"
        if number < args.rounds:
            time.sleep(max(0, args.interval_ms / 1000 - (time.monotonic() - start)))
    return "completed"


def save(stem, report):
    fields = ["round", "axis", "kind", "txAt", "echoAt", "rxAt", "tx", "echo", "rx",
              "elapsedMs", "rttMs", "echoDelayMs", "actualIntervalMs", "status", "timeout",
              "count", "deltaCounts", "version", "remainingHex", "readError", "chunks"]
    with stem.with_suffix(".json").open("x", encoding="utf-8") as stream:
        json.dump(report, stream, indent=2)
    with stem.with_suffix(".csv").open("x", encoding="utf-8", newline="") as stream:
        writer = csv.DictWriter(stream, fieldnames=fields)
        writer.writeheader()
        for row in report["rows"]:
            writer.writerow({**row, "chunks": json.dumps(row.get("chunks", []), separators=(",", ":"))})


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--axes", choices=("RA", "DEC", "both"), default="both")
    parser.add_argument("--rounds", type=int, choices=(100, 300, 1000), default=300)
    parser.add_argument("--interval-ms", type=int, choices=(500, 1000, 2000), default=1000)
    parser.add_argument("--timeout-ms", type=int, choices=(800, 1500, 3000, 5000), default=3000)
    parser.add_argument("--version", action="store_true", help="also read firmware once per selected axis")
    parser.add_argument("--confirm-stationary", action="store_true",
                        help="confirm tracking is off, both axes are stationary and other controllers are disconnected")
    args = parser.parse_args()
    if not args.confirm_stationary:
        parser.error("confirm the mount is stationary with --confirm-stationary")
    started = time.monotonic()
    report = {"schemaVersion": 1, "source": "skyportal", "utcStartedAt": stamp(),
              "endpoint": f"{ENDPOINT[0]}:{ENDPOINT[1]}", "options": vars(args), "rows": []}
    try:
        with socket.create_connection(ENDPOINT, 3) as conn:
            report["reason"] = run(conn, args, report)
    except KeyboardInterrupt:
        report["reason"] = "cancelled"
    except OSError as exc:
        report.update(reason="connect_failed", error=str(exc))
    report["durationMs"] = (time.monotonic() - started) * 1000
    samples = [row["rttMs"] for row in report["rows"] if row["kind"] == "position" and "count" in row]
    report["histogram"] = [0] * (len(BUCKETS_MS) + 1)
    for rtt in samples:
        report["histogram"][sum(rtt > bound for bound in BUCKETS_MS)] += 1
    if samples:
        pending = sorted(samples)
        report["rtt"] = {
            "minRttMs": pending[0], "medianRttMs": statistics.median(pending),
            "meanRttMs": statistics.mean(pending), "maxRttMs": pending[-1],
        }
        for label, rank in (("p95", .95), ("p99", .99), ("p99_5", .995)):
            report["rtt"][label + "RttMs"] = pending[math.ceil(rank * len(pending)) - 1]
    stem = Path(datetime.now().strftime("skyportal_probe_%Y%m%d_%H%M%S_%f"))
    save(stem, report)
    print(f'{report["reason"]} | {len(samples)} position replies | {stem}.json | {stem}.csv')
    return {"completed": 0, "cancelled": 130}.get(report["reason"], 1)


if __name__ == "__main__":
    raise SystemExit(main())
