import unittest

from scripts.inspect_skyportal_capture import summarize


def row(number, seconds, seq, data="", tx=False, flags="0x18"):
    port = 2000 if tx else 40000
    return f"{number}\t{seconds}\t{port}\t{seq}\t{len(data)//2}\t{flags}\t{data}\n"


class CaptureTest(unittest.TestCase):
    def test_split_frame_and_disconnect(self):
        data = summarize([
            row(268, "81.535978", 1, "3b03201101cb", True),
            row(272, "83.201321", 1, "3b03201101cb3b"),
            row(274, "84.328091", 8, "06112001fff9ac24"),
            row(452, "96.115159", 7, "3b03201101cb", True),
            row(463, "111.144478", 13, tx=True, flags="0x11"),
        ])
        self.assertEqual(data["positions"]["dec"][0]["count"], 0xfff9ac)
        self.assertEqual(data["slowPositionReplies"][0]["ms"], 2792.113)
        self.assertEqual(data["tcpClosePackets"], [463])
        self.assertEqual(data["unmatchedPositionRequests"], {"dec": [452]})
        self.assertEqual(data["motion"], "UNKNOWN")

    def test_manual_zero_does_not_count_as_tracking_zero(self):
        data = summarize([
            row(44, 1, 1, "3b0420102400a8", True),
            row(46, 2, 1, "3b0420102400a83b0410202401a7"),
            row(369, 3, 8, "3b06201006003bb7d23b06201107000000c2", True),
        ])
        self.assertEqual(data["manualZeroRequests"], [{"packet": 44, "axis": "ra"}])
        self.assertEqual([r["zero"] for r in data["trackingRequests"]], [False, True])

    def test_jog_frames_preserve_order_and_time(self):
        data = summarize([
            row(235, "78.036421", 1, "3b0420102505a2", True),
            row(237, "78.074141", 1, "3b0420102505a2"),
            row(238, "78.093026", 8, "3b0410202501a6"),
        ])
        self.assertEqual([r["direction"] for r in data["jogFrames"]], ["tx", "echo", "rx"])
        self.assertEqual(data["jogFrames"][0]["ms"], 78036.421)
        self.assertEqual(data["jogFrames"][2]["hex"], "3b0410202501a6")
        self.assertEqual(data["manualZeroRequests"], [])
        self.assertEqual(data["motion"], "UNKNOWN")

    def test_rate_ack_requires_ordered_echo(self):
        start, reply = "3b06201006003bb7d2", "3b0410200601c5"
        for wire, expected in [(start + reply, True), (reply, False), (start, False),
                               (start + "3b0411200701c3", False)]:
            audit = summarize([row(369, "89.014680", 1, start, True),
                               row(371, "89.034045", 1, wire)])
            req = audit["trackingRequests"][0]
            self.assertEqual(req["ack"], expected)
            self.assertFalse(req["zero"])
            if expected:
                self.assertEqual(req["elapsedMs"], 19.365)
        audit = summarize([row(1, 1, 1, start + start, True), row(2, 2, 1, start + reply)])
        self.assertFalse(any(r["ack"] for r in audit["trackingRequests"]))

    def test_offline_model_does_not_claim_calibration(self):
        # Same magnitude, opposite opcodes. The second frame is synthetic.
        data = summarize([row(1, 0, 1, "3b06201006003bb7d23b06201007003bb7d1", True)])
        plus, minus = [r["model1024"] for r in data["trackingRequests"]]
        self.assertEqual(plus["magnitude"], 15287)
        self.assertEqual(plus["arcsecPerSec"], 14.9287109375)
        self.assertEqual(minus["arcsecPerSec"], -plus["arcsecPerSec"])
        self.assertFalse(plus["verifiedOnHardware"])
        self.assertFalse(minus["verifiedOnHardware"])
        self.assertNotEqual(round(15.041067 * 1024), plus["magnitude"])

    def test_invalid_capture(self):
        for seq, payload in [(1, "3b"), (1, "3b0420102400a9"), (9, "3b0420102400a8")]:
            with self.assertRaises(ValueError):
                summarize([row(1, 0, seq, payload, True)])

    def test_ambiguous_responses_have_no_measured_latency(self):
        data = summarize([
            row(1, 0, 1, "3b03201101cb3b03201101cb", True),
            row(2, 2, 1, "3b03201101cb3b06112001fff9ac24"),
        ])
        self.assertEqual(data["ambiguousPositionAxes"], ["dec"])
        self.assertEqual(data["slowPositionReplies"], [])
