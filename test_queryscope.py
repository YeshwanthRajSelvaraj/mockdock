import unittest
import json
from pathlib import Path
from queryscope import analyze


class TestPlan(unittest.TestCase):
    def test_order(self):
        rows = analyze(json.loads(Path("sample.json").read_text()))
        self.assertEqual([r["depth"] for r in rows], [0, 1, 1])
        self.assertAlmostEqual(rows[2]["inclusive_ms"], 7.35)
        self.assertEqual(rows[1]["ratio"], 10.5)

    def test_no_actual(self):
        self.assertIsNone(analyze({"Plan": {"Node Type": "Limit"}})[0]["ratio"])

    def test_invalid(self):
        for data in [[], {}, {"Plan": {}}]:
            with self.assertRaises(ValueError):
                analyze(data)

    def test_zero(self):
        row = analyze({"Plan": {"Node Type": "Scan", "Plan Rows": 0, "Actual Rows": 2}})
        self.assertIsNone(row[0]["ratio"])
