import csv
import importlib.util
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest

spec = importlib.util.spec_from_file_location("probe", Path(__file__).parents[1] / "tools/skyportal_probe.py")
probe = importlib.util.module_from_spec(spec)
spec.loader.exec_module(probe)

RA = bytes.fromhex("3b03201001cc")
DEC = bytes.fromhex("3b03201101cb")
VERSION = bytes.fromhex("3b032010fecf")
RA_REPLY = bytes.fromhex("3b06102001fffffecd")
DEC_REPLY = bytes.fromhex("3b06112001000000c8")
RA_CHANGED = bytes.fromhex("3b06102001ffffffcc")


class Peer:
    def __init__(self, *chunks):
        self.chunks = iter(chunks)
        self.sent = []

    def settimeout(self, timeout):
        assert timeout > 0

    def sendall(self, data):
        self.sent.append(data)

    def recv(self, size):
        chunk = next(self.chunks)
        if isinstance(chunk, BaseException):
            raise chunk
        return chunk


class TestSkyPortalProbe(unittest.TestCase):
    def test_split_and_coalesced(self):
        peer = Peer(RA[:4], RA[4:] + RA_REPLY)
        row = {}
        probe.query(peer, "RA", "position", 3000, row)
        self.assertEqual(peer.sent, [RA])
        self.assertEqual(row["count"], 0xFFFFFE)
        self.assertEqual(len(row["chunks"]), 2)
        self.assertEqual(row["status"], "ok")

    def test_only_fixed_queries(self):
        peer = Peer(VERSION + bytes.fromhex("3b051020fe0507c1"))
        row = {}
        probe.query(peer, "RA", "version", 3000, row)
        self.assertEqual(peer.sent, [VERSION])
        self.assertEqual(row["version"], "5.07")
        for axis, cmd in (("RA", "slew"), ("1.2.3.4", "position"), ("RA", 0x24)):
            with self.assertRaises(KeyError):
                probe.query(peer, axis, cmd, 3000, {})
        self.assertEqual(peer.sent, [VERSION])

    def test_partial_timeout_ends_connection_session(self):
        peer = Peer(DEC, DEC_REPLY[:5], TimeoutError("delayed"))
        args = SimpleNamespace(axes="DEC", version=False, rounds=2, timeout_ms=3000)
        report = {"rows": []}
        self.assertEqual(probe.run(peer, args, report), "timeout")
        self.assertEqual(peer.sent, [DEC])
        self.assertEqual(report["rows"][0]["remainingHex"], DEC_REPLY[:5].hex())

    def test_checksum_and_ctrl_c(self):
        for part, status in ((RA_REPLY[:-1] + b"\x00", "invalid"), (KeyboardInterrupt(), "cancelled")):
            row = {}
            peer = Peer(RA, part)
            if status == "cancelled":
                with self.assertRaises(KeyboardInterrupt):
                    probe.query(peer, "RA", "position", 3000, row)
            else:
                probe.query(peer, "RA", "position", 3000, row)
            self.assertEqual(row["status"], status)

    def test_encoder_motion_and_exports(self):
        peer = Peer(RA + RA_REPLY, RA + RA_CHANGED)
        args = SimpleNamespace(axes="RA", version=False, rounds=3, interval_ms=0, timeout_ms=3000)
        report = {"rows": []}
        self.assertEqual(probe.run(peer, args, report), "encoder_motion")
        self.assertEqual(peer.sent, [RA, RA])
        self.assertEqual(report["rows"][1]["deltaCounts"], 1)
        with tempfile.TemporaryDirectory() as directory:
            stem = Path(directory) / "test"
            probe.save(stem, report)
            self.assertEqual(json.loads(stem.with_suffix(".json").read_text()), report)
            with stem.with_suffix(".csv").open(newline="") as stream:
                self.assertEqual(list(csv.DictReader(stream))[1]["deltaCounts"], "1")


if __name__ == "__main__":
    unittest.main()
