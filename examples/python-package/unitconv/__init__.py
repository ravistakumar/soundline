"""Convert lengths and masses between metric and imperial units.

Each unit is kept as an exact fraction of a metre or a kilogram, and a result is rounded to a
float once, at the end. DESIGN.md says where each fraction comes from.
"""

from fractions import Fraction

__all__ = ["UNITS", "convert"]

# What each unit measures, and how many metres or kilograms it is. Every number is exact by
# definition: none is a measurement. DESIGN.md gives the definitions.
UNITS = {
    "mm": ("length", Fraction(1, 1000)),
    "cm": ("length", Fraction(1, 100)),
    "m": ("length", Fraction(1)),
    "km": ("length", Fraction(1000)),
    "in": ("length", Fraction("0.0254")),
    "ft": ("length", Fraction("0.3048")),
    "yd": ("length", Fraction("0.9144")),
    "mi": ("length", Fraction("1609.344")),
    "g": ("mass", Fraction(1, 1000)),
    "kg": ("mass", Fraction(1)),
    "oz": ("mass", Fraction("0.028349523125")),
    "lb": ("mass", Fraction("0.45359237")),
}

# Names people use for temperatures. A temperature scale needs an offset as well as a factor, and
# unitconv only multiplies, so these get their own error instead of "unknown unit".
TEMPERATURES = {"C", "F", "K", "degC", "degF", "°C", "°F", "celsius", "fahrenheit", "kelvin"}


def convert(value, from_unit, to_unit):
    """Return value, given in from_unit, in to_unit, as a float.

    value is an int, a float, a Fraction, or a string such as "2.5", which is read exactly.
    Raises ValueError for an unknown unit, a temperature, or a length converted to a mass.
    """
    from_kind, from_factor = _unit(from_unit)
    to_kind, to_factor = _unit(to_unit)
    if from_kind != to_kind:
        raise ValueError(f"cannot convert {from_kind} ({from_unit}) to {to_kind} ({to_unit})")
    return float(Fraction(value) * from_factor / to_factor)


def _unit(name):
    if name in UNITS:
        return UNITS[name]
    if name in TEMPERATURES:
        raise ValueError(
            f"temperatures are not supported: {name!r} needs an offset as well as a factor, "
            "and unitconv only multiplies"
        )
    raise ValueError(f"unknown unit {name!r}: unitconv knows {', '.join(UNITS)}")
