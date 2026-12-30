"""Offline audit of a recorded SkyPortal AUX stream. No live capture or replay."""
import argparse
from decimal import Decimal
import json
from pathlib import Path
import subprocess


def frames(rows, closes):
    """Reassemble each direction separately. Refuse gaps and invalid frames."""
    pending = {True: bytearray(), False: bytearray()}
    expected_seq = {}
    for row in rows:
        number, seconds, port, seq, length, flags, payload = row.rstrip("\n").split("\t")
        packet, tx = int(number), int(port) == 2000
        if int(flags, 16) & 5:  # FIN or RST, not a motor state
            closes.append(packet)
        if not int(length):
            continue
        chunk = bytes.fromhex(payload)
        if int(seq) != expected_seq.get(tx, 1) or len(chunk) != int(length):
            raise ValueError(f"packet {packet}: incomplete or unordered TCP stream")
        expected_seq[tx] = int(seq) + len(chunk)
        buf = pending[tx]
        buf.extend(chunk)
        while len(buf) >= 2:
            if buf[0] != 0x3B or not 3 <= buf[1] <= 32:
                raise ValueError(f"packet {packet}: invalid AUX header")
            size = buf[1] + 3
            if len(buf) < size:
                break
            frame = bytes(buf[:size])
            del buf[:size]
            if sum(frame[1:]) % 256:
                raise ValueError(f"packet {packet}: invalid AUX checksum")
            yield packet, Decimal(seconds), tx, frame
    if any(pending.values()):
        raise ValueError("incomplete AUX frame at end of capture")


def summarize(rows):
    # Only label observed requests, never infer mechanical state. Ambiguous
    # overlapping replies are excluded from latency calculations.
    closes, rates, manual, slow = [], [], [], []
    positions = {"ra": [], "dec": []}
    jog_frames = []
    pending_rates = {}
    waiting = {}
    ambiguous = set()
    for packet, at, tx, frame in frames(rows, closes):
        src, dst, cmd = frame[2:5]
        data = frame[5:-1]
        axis = {0x10: "ra", 0x11: "dec"}.get(dst if src == 0x20 else src)
        if not axis:
            continue
        if cmd in (0x24, 0x25):
            direction = "tx" if tx else "echo" if src == 0x20 else "rx"
            jog_frames.append(dict(packet=packet, ms=float(at * 1000), direction=direction,
                                   axis=axis, hex=frame.hex()))
        if cmd in (6, 7):
            key = (axis, cmd)
            if tx and src == 0x20:
                request = dict(packet=packet, axis=axis, command=cmd, data=data.hex(),
                               txHex=frame.hex(), zero=data == bytes(3), ack=False)
                if len(data) == 3:
                    magnitude = int.from_bytes(data, "big")
                    request["model1024"] = dict(
                        magnitude=magnitude,
                        arcsecPerSec=(1 if cmd == 6 else -1) * magnitude / 1024,
                        verifiedOnHardware=False)
                rates.append(request)
                # An overlapping command with the same address and opcode has
                # an indistinguishable ACK. Don't credit it to either request.
                if key in pending_rates:
                    pending_rates[key] = None
                else:
                    pending_rates[key] = (request, at)
            elif not tx and pending_rates.get(key):
                request, sent = pending_rates[key]
                if src == 0x20 and frame.hex() == request["txHex"] and "echo" not in request:
                    request["echo"] = packet
                elif dst == 0x20 and data == bytes([1]) and "echo" in request:
                    request.update(ack=True, rx=packet, rxHex=frame.hex(),
                                   elapsedMs=float((at - sent) * 1000))
                    del pending_rates[key]
                else:
                    pending_rates[key] = None
        if tx and src == 0x20:
            if cmd in (0x24, 0x25) and data == bytes(1):
                manual.append(dict(packet=packet, axis=axis))
            if cmd == 1 and not data:
                waiting.setdefault(axis, []).append([packet, at, False])
        elif not tx and cmd == 1 and axis in waiting:
            requests = waiting[axis]
            if src == 0x20 and not data:
                requests[-1][2] = True
            elif dst == 0x20 and len(data) == 3:
                positions[axis].append(dict(packet=packet, seconds=float(at), count=int.from_bytes(data, "big")))
                if len(requests) != 1 or not requests[0][2]:
                    ambiguous.add(axis)
                    continue
                sent, start, _ = requests[0]
                elapsed = (at - start) * 1000
                if elapsed >= 1000:
                    slow.append(dict(axis=axis, tx=sent, rx=packet, ms=float(elapsed)))
                del waiting[axis]
    if not any(positions.values()) and not rates and not jog_frames:
        raise ValueError("no relevant AUX exchanges found")
    return dict(motion="UNKNOWN", trackingRequests=rates, manualZeroRequests=manual,
                jogFrames=jog_frames,
                positions=positions, slowPositionReplies=slow, tcpClosePackets=closes,
                unmatchedPositionRequests={k: [q[0] for q in v] for k, v in waiting.items()},
                ambiguousPositionAxes=sorted(ambiguous))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pcap", type=Path)
    parser.add_argument("--stream", required=True, type=int)
    args = parser.parse_args()
    if not args.pcap.is_file() or args.stream < 0:
        parser.error("supply an existing capture file and nonnegative TCP stream number")
    cmd = ["tshark", "-n", "-r", str(args.pcap.resolve()), "-Y",
           f"tcp.stream=={args.stream} && tcp.port==2000", "-T", "fields"]
    for field in ("frame.number", "frame.time_relative", "tcp.dstport", "tcp.seq",
                  "tcp.len", "tcp.flags", "tcp.payload"):
        cmd.extend(["-e", field])
    try:
        with subprocess.Popen(cmd, stdout=subprocess.PIPE, text=True) as p:
            result = summarize(p.stdout)
        if p.returncode:
            parser.error("tshark failed")
    except (OSError, ValueError) as error:
        parser.error(str(error))
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
