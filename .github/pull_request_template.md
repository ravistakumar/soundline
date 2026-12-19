## What and why

<!-- What this changes and the problem it solves. Link the issue if there is one. -->

## How it was checked

<!-- For code: the test that fails without this change. For a change to a CLAIMS file: the
     commands you ran and what check printed, and the break you tried on purpose. -->

## Checklist

- [ ] `make check` passes. Its last line: <!-- paste it -->
- [ ] For a change to Go code: a test that failed before the change and passes after it.
- [ ] For a change to a command's output or exit status: `sh scripts/e2e.sh` and `make demo-check` pass.
- [ ] For a change to the format: `docs/format.md`, the parser and its fixtures change together.
- [ ] No command in a CLAIMS file was weakened, no limit whose case still fails was deleted, and no error code was renamed.
- [ ] Every `GREEN.md` was written by `soundline page` (`make page`), not by hand, and no read claim was stamped for files nobody read.
- [ ] No new module: standard library only, and no `go.sum`.
- [ ] Docs and `CHANGELOG.md` say what changed.
- [ ] A person has read and run everything here. Commits have subjects like `area: lower-case sentence` and carry no assistant attribution lines.
