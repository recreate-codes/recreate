# PRD: Start a project (`recreate init`)

| | |
| --- | --- |
| Area | CLI |
| Command | `recreate init <challenge> [--language <lang>] [directory]` |
| Status | Shipped (550a32b; language prompt in f8da383) |
| Related | [Run tests and unlock stages](07-run-tests-and-unlock-stages.md), [Challenge authoring](17-challenge-authoring-and-releases.md) |

## Summary

Creates a ready-to-code project folder for a challenge in the learner's chosen language: starter
code, a Dockerfile, the tester and the stage list, already a git repo with a first commit.

## Goals

- One command from "I want to build this system in my language" to an editable project.
- The learner owns the folder. It's a normal git repo they can push anywhere.
- Works offline once the project is created (only `init` needs the network).

## Non-goals

- Picking up an existing folder (no "adopt" command).
- Installing toolchains on the host.

## User stories

- As a learner, I want to choose my language from a menu if I don't pass one.
- As a learner scripting this, I want to pass `--language` and never be prompted.
- As a learner, I want the folder named sensibly and to be told what to do next.

## Experience

```
$ recreate init <challenge>
Which language do you want to use?
  1) go
  2) node
  3) python
Pick 1-3 [1]: 3
Downloading the python starter code for <challenge>...

Ready in ./recreate-<challenge>-python

Stage 1: <stage 1 title>
  https://<site>/<challenge>/<stage-1-slug>

Next:
  cd recreate-<challenge>-python
  recreate test
```

The project contains the starter code (`app/main.*`), `Dockerfile`, `build.sh`, `run.sh`,
ignore files, `recreate.toml` (`id`, `challenge`, `language`, `stage = 1`) and a hidden
`.recreate/` folder (tester and stage list). There's one commit, "Start the challenge", by "re:Create".

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| INIT-1 | Language from `--language X`, `-l X` or `--language=X`. Otherwise a numbered menu of the challenge's languages, where Enter picks the first. Accept a number or a name, and re-ask on anything else | |
| INIT-2 | When there's no terminal for input (piped or CI) and no `--language`, fail with "pick a language with --language (go, node, python)" | No hanging prompt |
| INIT-3 | Default folder is `recreate-<challenge>-<language>`. An optional folder argument overrides it | |
| INIT-4 | Never overwrite: an existing folder is an error ("<dir> already exists") | |
| INIT-5 | Download the template, the tester for the learner's CPU (Linux build, because it runs in Docker) and the stage list from the **latest release**. Nothing is written until all three have downloaded | An unknown challenge or language gives a clear error and leaves no folder |
| INIT-6 | Give each project a random unique id, used to track it on the site | Two folders of the same challenge are tracked separately |
| INIT-7 | Create a git repo with one commit. If git is missing, print a note and carry on | The files are still ready |
| INIT-8 | Unknown flags or too many arguments → a usage error | |
| INIT-9 | Refuse archive entries that would write outside the project folder | |
| INIT-10 | The release location can be overridden (including a local folder) for development | |

## Edge cases

- No network: the download fails with the URL and the reason.
- The starter template must **fail** stage 1. This is checked on every release.

## Metrics

- Inits per challenge and language, and the share of inits followed by a first `recreate test`.
