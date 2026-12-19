"""The command line: python3 -m unitconv VALUE FROM TO, such as python3 -m unitconv 3 ft m."""

import sys

from . import convert

USAGE = "usage: python3 -m unitconv VALUE FROM TO   (for example: python3 -m unitconv 3 ft m)"


def main(args):
    if len(args) != 3:
        print(USAGE, file=sys.stderr)
        return 2
    value, from_unit, to_unit = args
    try:
        result = convert(value, from_unit, to_unit)
    except (ValueError, OverflowError) as err:
        print(f"unitconv: {err}", file=sys.stderr)
        return 1
    text = repr(result)
    if text.endswith(".0"):
        text = text[:-2]
    print(f"{text} {to_unit}")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
