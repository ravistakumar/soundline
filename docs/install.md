# Install

Every way to install soundline: the skills, the program and the agent plugins. The short version is
in the [README](../README.md#start).

## The skills

| Way | Command | Where the skills go |
| --- | --- | --- |
| [skills CLI](https://skills.sh/) (Node.js) | `npx skills add ravistakumar/soundline` | `.agents/skills/` in the project, linked into `.claude/skills/`; with `-g`, `~/.agents/skills/` and `~/.claude/skills/` |
| GitHub CLI (`gh skill` is in preview) | `gh skill install ravistakumar/soundline --all` | `.agents/skills/` in the project; `--agent claude-code` for `.claude/skills/`, `--scope user` for your home folder |
| By hand | `git clone --depth 1 https://github.com/ravistakumar/soundline`, then `mkdir -p .agents/skills && cp -R soundline/skills/* .agents/skills/` | wherever you copy them |

To take one skill, add `--skill write-claims-file` to `npx skills add`, or give `gh skill install`
the name instead of `--all`. Codex, Copilot, OpenCode, Antigravity and other agents read skills from
`.agents/skills/`; Claude Code reads `.claude/skills/`. Any agent that reads `SKILL.md` folders
takes the folders under [skills/](../skills/) as they are. None of these ways has been run against
this repository yet: each line is the form its tool documents.

## The program

soundline runs on macOS and Linux. It needs Go 1.25 or later to build.

```sh
go install github.com/ravistakumar/soundline/cmd/soundline@latest
soundline version
```

`go install` puts the program in `$(go env GOPATH)/bin`, or in `$GOBIN` when that is set; that
folder must be on your `PATH`. Before the first release, `soundline version` prints a
pseudo-version such as `soundline v0.0.0-<date>-<commit>`.
From a clone, `make build` writes `bin/soundline`. Release archives with `SHA256SUMS` will come
with the first release ([docs/releasing.md](releasing.md)); the macOS binaries in them are
not signed.

soundline itself needs only `/bin/sh` to run the commands in `CLAIMS`; the commands need their own
tools, such as Go, Node.js or Python.

## Agent plugins

The repository is also a Claude Code plugin and an Agent Plugins package. A plugin carries the
skills only: no hook, and not the program. Install the plugin or the loose skills, not both, or
every skill is loaded twice. None of these lines has been run: each is the form its tool
documents.

| Agent | Install line | Source |
| --- | --- | --- |
| Claude Code | `/plugin install ravistakumar/soundline` | Claude Code docs: v2.1.337 or later |
| Claude Code, from the shell | `claude plugin install soundline --marketplace ravistakumar/soundline` | Claude Code docs: v2.1.292 or later |
| Copilot CLI | `copilot plugin marketplace add ravistakumar/soundline`, then `copilot plugin install soundline@soundline` | Copilot CLI plugin reference: it also reads `.claude-plugin/marketplace.json` |
| Antigravity CLI | `agy plugin install https://github.com/ravistakumar/soundline` | Antigravity CLI docs: a `plugin.json` at the root |
| Codex | no plugin line yet: use the skills above | |

## What each skill does

| Skill | Used when | Started by | Needs |
| --- | --- | --- | --- |
| [write-claims-file](../skills/write-claims-file/SKILL.md) | a repository has no `CLAIMS` file yet, or its docs claim more than its checks show | you, by asking | the program, to run `lint` and `check`; without it, the agent runs each command by hand |
| [keep-claims-true](../skills/keep-claims-true/SKILL.md) | `soundline check` failed, or a change alters what the repository claims | the agent, or you | the program, or the commands run by hand |
| [check-claims-in-ci](../skills/check-claims-in-ci/SKILL.md) | you want `soundline check` in CI | you, by asking | a CI job with Go for the Action, or the program for another CI |

Each skill is a folder under [skills/](../skills/) with a `SKILL.md` in the open Agent Skills format.
Each says what it needs and checks it first, and says what to do by hand when the program is
missing. No skill installs a program, saves settings or pushes without the user's yes, and none
stamps a read claim unless the user says that a person read the files. Whether an agent picks a
skill on its own depends on the agent; the skills' trigger tests ([evals/](../evals/README.md)) have
not been run with a real agent yet.
