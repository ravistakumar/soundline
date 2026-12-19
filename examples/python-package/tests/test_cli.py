import os
import subprocess
import sys
import unittest

# The example's folder, so that python3 -m unitconv finds the package wherever the tests run from.
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def run(*command):
    return subprocess.run(command, cwd=ROOT, capture_output=True, text=True)


class CommandLineTests(unittest.TestCase):
    def test_converts(self):
        done = run(sys.executable, "-m", "unitconv", "3", "ft", "m")
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertEqual(done.stdout, "0.9144 m\n")

    def test_whole_results_have_no_decimal_point(self):
        done = run(sys.executable, "-m", "unitconv", "1", "ft", "in")
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertEqual(done.stdout, "12 in\n")

    def test_unknown_unit(self):
        done = run(sys.executable, "-m", "unitconv", "1", "ft", "parsec")
        self.assertEqual(done.returncode, 1)
        self.assertEqual(done.stdout, "")
        self.assertIn("unknown unit 'parsec'", done.stderr)

    def test_usage(self):
        done = run(sys.executable, "-m", "unitconv", "3", "ft")
        self.assertEqual(done.returncode, 2)
        self.assertIn("usage: python3 -m unitconv VALUE FROM TO", done.stderr)

    # README.md tells people on Windows to start the command line with the py launcher. This test
    # runs that line. The launcher comes with Python only on Windows, so elsewhere it is skipped.
    @unittest.skipUnless(sys.platform == "win32", "the py launcher comes with Python only on Windows")
    def test_py_launcher(self):
        done = run("py", "-m", "unitconv", "3", "ft", "m")
        self.assertEqual(done.returncode, 0, done.stderr)
        self.assertEqual(done.stdout, "0.9144 m\n")


if __name__ == "__main__":
    unittest.main()
