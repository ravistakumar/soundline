"""Run this example's tests and print the id of each skipped test, one per line.

soundline reads the list as a lines suite: see the suite unittest in CLAIMS. A test's id, such as
tests.test_cli.CommandLineTests.test_py_launcher, is the same in every Python 3, while the text of
python3 -m unittest -v changed in Python 3.11, so the script prints ids and nothing else on
standard output. unittest's usual report goes to standard error. The script exits 1 when a test
fails or when no test ran, so that a broken run is never read as a short list of skips.

Run it from anywhere: python3 tools/list_skips.py
"""

import os
import sys
import unittest

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def main():
    sys.path.insert(0, ROOT)
    tests = unittest.defaultTestLoader.discover(os.path.join(ROOT, "tests"), top_level_dir=ROOT)
    result = unittest.TextTestRunner(stream=sys.stderr, verbosity=1).run(tests)
    for test, _reason in result.skipped:
        print(test.id())
    if result.testsRun == 0 or not result.wasSuccessful():
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
