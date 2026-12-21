# PRD: Install the CLI

| | |
| --- | --- |
| Area | Onboarding |
| URLs | `/install` (page), `/install.sh` (script) |
| Status | Shipped (550a32b; update note added in 911966b and 29517c8) |
| Related | [Start a project](06-start-a-project.md), [CLI updates](16-cli-updates.md) |

## Summary

Get the two things a learner needs, **Docker** and the **`recreate`** command, with one copy-paste
command on macOS and Linux and a short manual step on Windows.

## Goals

- From zero to `recreate init` in under two minutes.
- No sudo and no package manager needed.
- Tell the learner, after installing, if Docker is missing or the install folder isn't on their PATH.

## Non-goals

- Installing Docker for the learner.
- Installing language toolchains. Docker images bring them.

## User stories

- As a macOS or Linux user, I want to install with one command.
- As a Windows user, I want clear manual steps.
- As a learner, I want to know that the tool keeps itself up to date and how to turn that off.

## Experience

**`/install` page**
1. *Docker*: install Docker Desktop (macOS/Windows) or Docker Engine (Linux) and start it. You never type Docker commands yourself.
2. *The recreate command*: `curl -fsSL <SITE_URL>/install.sh | sh`. On Windows, download
   `recreate-windows-amd64.exe` from the latest release, rename it to `recreate.exe` and put it on your PATH.
   A note says that recreate updates itself about once a day, that `recreate update` updates
   right away, and that `recreate update --auto=off` turns automatic updates off.
3. *Start a challenge*: `recreate init <challenge>`, `cd recreate-<challenge>-<language>`, `recreate test`, and the language
   list. You don't need the languages installed.

**Install script output**
```
Downloading https://github.com/<repo>/releases/latest/download/recreate-darwin-arm64
Installed recreate to /Users/me/.local/bin/recreate
Add /Users/me/.local/bin to your PATH to run it from anywhere.      (only if needed)
Next: install Docker from https://docs.docker.com/get-started/get-docker/   (only if missing)
```

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| INS-1 | Detect the OS (macOS, Linux) and CPU (amd64, arm64) and download the matching binary from the latest release | `x86_64`/`amd64` → amd64. `arm64`/`aarch64` → arm64 |
| INS-2 | Unsupported CPU or OS → a clear message and exit 1. Windows is pointed to the install page | |
| INS-3 | Install to `~/.local/bin`, or to `RECREATE_INSTALL_DIR` if set, creating the folder if needed | No sudo |
| INS-4 | Warn when the install folder isn't on PATH, and when Docker isn't installed | |
| INS-5 | The script and page are built with the real repo and site URL | |
| INS-6 | The default install location is writable by the user, so automatic updates work | |

## Edge cases

- Behind a proxy: curl's own proxy settings apply.
- Re-running the script overwrites the binary, which is a valid way to reinstall.

## Metrics

- Script downloads, and the first `init` after install (from release download counts).
