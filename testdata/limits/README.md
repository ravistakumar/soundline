# The cases of soundline's own limits

Each folder here is the case of one limit in soundline's own [CLAIMS](../../CLAIMS) file. Every
case must fail, for the reason its limit names. If one starts to pass, `soundline check` fails
with E-LIMIT-PASSED: the limit no longer holds, and the limit, its case and its line under
[Limits](../../README.md#limits) in the README must go.

| Folder | Limit | How it fails |
| --- | --- | --- |
| `decimal` | `whole-numbers` | a count whose command prints `83.4` is refused with E-COUNT-OUTPUT |
| `other-formats` | `no-yaml` | the same claims written in YAML and in JSON are refused by `lint` |
| `glob` | `no-globs` | a read claim's `*.txt` is taken as a file name, which does not exist |
| `old-report` | `report-from-this-run` | a JUnit report older than the run is refused with E-SUITE-OUTPUT |
