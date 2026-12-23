import unittest
import tempfile
from pathlib import Path
from dataclean import clean


class Cleaning(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.source = Path(tmp.name, "input.csv")
        self.out = Path(tmp.name, "output.csv")

    def test_normalize(self):
        report = clean(Path("sample.csv"), self.out, ["name"])
        self.assertEqual(report, dict(input=4, invalid=1, duplicates=1, output=2))
        self.assertIn('002,"Kim, J",Seoul', self.out.read_text())

    def test_invalid(self):
        for text in ("x,X\n1,2", "a,b\n1", "a,\n1,2"):
            self.source.write_text(text)
            with self.assertRaises(ValueError):
                clean(self.source, self.out)

    def test_no_overwrite(self):
        self.out.write_text("keep")
        with self.assertRaises(FileExistsError):
            clean(Path("sample.csv"), self.out)
        self.assertEqual(self.out.read_text(), "keep")

    def test_column(self):
        self.source.write_text('"a""b",select\n1,"a\nb"\n')
        self.assertEqual(clean(self.source, self.out, ['a"b'])["output"], 1)
        with self.assertRaises(ValueError):
            clean(self.source, self.out, ["missing"])
