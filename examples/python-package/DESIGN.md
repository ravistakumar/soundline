# How unitconv is built

unitconv keeps one number for each unit: how many metres, or how many kilograms, the unit is. To
convert, it multiplies by the number of the unit it was given and divides by the number of the
unit it was asked for.

## Where the factors come from

The claim `exact-factors` in [CLAIMS](CLAIMS) says that every number in the table is exact by
definition, so that a result's only error is the final rounding to a float. A test cannot show
this. A test that checks `convert(1, "in", "mm") == 25.4` repeats the number the table holds, and a
wrong number written in both places would pass. So the claim rests on this argument instead, which
takes the units one group at a time.

- **mm, cm, m, km, g and kg.** The metre and the kilogram are base units of the SI, and the
  prefixes milli, centi and kilo are exact powers of ten (the SI Brochure, 9th edition, 2019,
  section 3). The table holds 1/1000, 1/100, 1 and 1000.
- **in, ft, yd and mi.** The international yard and pound agreement of 1959 defined the yard as
  exactly 0.9144 metres. The foot is a third of a yard, 0.3048 m; the inch is a thirty-sixth,
  0.0254 m; the mile is 1760 yards, 1609.344 m. Each of these is a finite decimal, so each is
  exact.
- **lb and oz.** The same agreement defined the pound as exactly 0.45359237 kilograms. The ounce
  is a sixteenth of a pound, 0.028349523125 kg, also a finite decimal and so also exact.

The table writes the six metric factors as whole numbers or ratios of whole numbers, such as
`Fraction(1, 1000)`, and the six others as decimal strings, such as `Fraction("0.3048")`. Either
way Python keeps each one exactly as written: none passes through a binary float. The conversion multiplies and divides
fractions, which is exact. Only the last step, `float(...)`, rounds, and Python rounds the
division of two integers correctly. So a result is the float nearest the exact answer. The tests
in `RoundingTests` check this on cases where multiplying floats gives another answer, such as
0.9144000000000001 for 3 ft in metres.

The argument does not cover:

- Older definitions of the same names. The US survey foot, 1200/3937 m, for one, differs from the
  international foot by about two parts in a million. unitconv knows only the international units.
- The value it is given. A float such as 0.1 is not exactly one tenth, and unitconv converts the
  float it receives. Pass the string `"0.1"` to convert exactly one tenth.

The table has 12 units.
