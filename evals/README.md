# Trigger evals for the skills

An agent loads a skill when the skill's `description` fits the request in front of it. The files
here test that choice for the three skills in `skills/`, one file per skill:

| Skill | Queries |
| --- | --- |
| `write-claims-file` | `triggers/write-claims-file.json` |
| `keep-claims-true` | `triggers/keep-claims-true.json` |
| `check-claims-in-ci` | `triggers/check-claims-in-ci.json` |

Each file is a JSON array of 20 objects. Ten have `"should_trigger": true`: requests the skill
must answer. Ten have `"should_trigger": false`: near misses that share words with the skill but
belong to another skill or to none, such as an insurance or legal claim, a claim in a login token,
a test that fails in a repository without a CLAIMS file, an edit to AGENTS.md, a changelog entry or
a coverage report.

```json
{"query": "set up soundline for this Go module", "should_trigger": true}
```

A near miss in one file is often a hit in another: a failing `soundline check` is a near miss for
`write-claims-file` and a hit for `keep-claims-true`. Together, the three files check that the
three descriptions divide the work between them.

## Status

Not run yet as described below: no agent has been given these queries in sessions of its own, so
nothing here shows that an agent loads a skill by itself.

One weaker run was made on 2026-12-21. A language model was given only the three skills' names
and descriptions and the 60 queries, in a shuffled order and without their labels, and was asked
which skill it would load for each query, or none. That was done three times, each with another
order. In each of the three, every `true` query got the skill of its file and no `false` query
did: 20 of 20 for each skill. This shows that the three descriptions tell these 60 queries apart,
and no more than that: the model saw all the queries at once, had no work to do and no other tool
or skill to choose, and judged descriptions that the queries were written for.

The queries were written with the skills, by the same author, so they share the skills' blind
spots; queries taken from real agent sessions would test the descriptions better.

## How to run them

1. In an empty project, install the three skills and nothing else from soundline in the agent
   under test, for example with `npx skills add ravistakumar/soundline`. Note whether the
   `soundline` program is on PATH, and say so with the results.
2. For each query, start a new session, send the query as the first message, and record whether
   the agent loaded the skill that the file is named after. End the session there: the eval is
   about the choice of skill, not about the work.
3. Send each query three times, each time in a new session. Its trigger rate is the number of
   loads divided by three.
4. A `true` query passes when its rate is 0.5 or more; a `false` query passes when its rate is
   below 0.5. Report the passes out of 20 for each skill, with the agent, its version and the
   date.

How to see that a skill was loaded depends on the agent: look for the skill's name among the tool
calls in the session's transcript. That has not been tried here.

## Changing a description

Change a description only against these numbers. Before the first change, split each file into 12
queries for tuning (6 of each kind) and 8 for checking, and keep the split: never move a query
from one part to the other. Change the description, run the 12, and keep the change only when the
8 improve as well. Then write 5 to 10 new queries and run them once, since a description tuned on
20 queries can fit those 20 and nothing else.

Keep the description true. It says what the skill does and names the words an agent will meet:
soundline, CLAIMS, GREEN.md, the codes that start with `E-`. A description that says the skill is
the best choice, or tells the agent to always load it, raises the trigger rate and makes every
answer worth less.
