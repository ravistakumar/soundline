import unittest

import unitconv
from unitconv import convert


class LengthTests(unittest.TestCase):
    def test_inch_is_25_4_mm(self):
        self.assertEqual(convert(1, "in", "mm"), 25.4)

    def test_mile_is_1_609344_km(self):
        self.assertEqual(convert(1, "mi", "km"), 1.609344)

    def test_yard_is_3_feet_and_36_inches(self):
        self.assertEqual(convert(1, "yd", "ft"), 3.0)
        self.assertEqual(convert(1, "yd", "in"), 36.0)

    def test_metric_prefixes(self):
        self.assertEqual(convert(1, "km", "m"), 1000.0)
        self.assertEqual(convert(1, "m", "cm"), 100.0)
        self.assertEqual(convert(1, "cm", "mm"), 10.0)


class MassTests(unittest.TestCase):
    def test_pound_is_0_45359237_kg(self):
        self.assertEqual(convert(1, "lb", "kg"), 0.45359237)

    def test_pound_is_16_ounces(self):
        self.assertEqual(convert(1, "lb", "oz"), 16.0)

    def test_ounce_in_grams(self):
        self.assertEqual(convert(1, "oz", "g"), 28.349523125)


class RoundingTests(unittest.TestCase):
    # Each of these is a case where multiplying and dividing floats gives a different answer,
    # such as 0.9144000000000001 for 3 ft in metres. unitconv works with exact fractions and
    # rounds once, so it gives the float nearest the exact answer.
    def test_rounded_once(self):
        cases = [
            (3, "ft", "m", 0.9144),
            (3, "in", "cm", 7.62),
            (7, "in", "cm", 17.78),
            (6, "ft", "cm", 182.88),
        ]
        for value, from_unit, to_unit, want in cases:
            with self.subTest(value=value, from_unit=from_unit, to_unit=to_unit):
                self.assertEqual(convert(value, from_unit, to_unit), want)

    def test_decimal_strings_are_exact(self):
        self.assertEqual(convert("0.1", "km", "m"), 100.0)
        self.assertEqual(convert("2.5", "ft", "in"), 30.0)


class RefusalTests(unittest.TestCase):
    def test_length_to_mass(self):
        with self.assertRaisesRegex(ValueError, "cannot convert length .* to mass"):
            convert(1, "m", "kg")

    def test_mass_to_length(self):
        with self.assertRaisesRegex(ValueError, "cannot convert mass .* to length"):
            convert(1, "lb", "ft")

    def test_unknown_unit(self):
        with self.assertRaisesRegex(ValueError, "unknown unit 'parsec'"):
            convert(1, "parsec", "km")


class TableTests(unittest.TestCase):
    def test_every_unit_measures_length_or_mass(self):
        for name, (kind, factor) in unitconv.UNITS.items():
            with self.subTest(unit=name):
                self.assertIn(kind, ("length", "mass"))
                self.assertGreater(factor, 0)

    def test_every_unit_converts_to_itself(self):
        for name in unitconv.UNITS:
            with self.subTest(unit=name):
                self.assertEqual(convert(5, name, name), 5.0)


if __name__ == "__main__":
    unittest.main()
