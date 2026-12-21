# PRD: CLI updates (`recreate update` and automatic updates)

| | |
| --- | --- |
| Area | CLI |
| Commands | `recreate update [--check] [--force] [--auto=on\|off]` (alias `upgrade`) |
| Status | Shipped: manual update in 911966b, automatic updates in 29517c8 |
| Related | [Install the CLI](05-install-the-cli.md) |

## Summary

Learners should always run the latest CLI without thinking about it. `recreate update` updates
right away. On top of that, the CLI updates itself quietly in the background at most once a day,
the way Claude Code does. The new version takes effect the next time it runs.

## Goals

- Almost everyone runs the latest version within a day of a release.
- Never break the running command, and never leave a half-written or tampered binary.
- Respect package managers and machines where the learner can't write the file.
- Easy to turn off.

## Non-goals

- Release channels (beta or nightly), or rolling back to an older version.

## User stories

- As a learner, I want to update now with one command, or just check whether there's an update.
- As a learner, I don't want to think about updates at all.
- As a Homebrew or Nix user, I want the CLI to leave updating to my package manager.
- As a learner on a locked-down machine or in CI, I want automatic updates off.

## Experience

**Manual**
```
$ recreate update
Downloading recreate v0.5.0...
Updated recreate v0.4.0 → v0.5.0.

$ recreate update --check
recreate v0.5.0 is out (you have v0.4.0). Run `recreate update` to get it.

$ recreate update
recreate v0.5.0 is the latest version.
```

**Automatic**: after a normal command finishes, at most one line on stderr:
- "recreate updated itself to v0.5.0 (from v0.4.0). The new version runs next time."
- "recreate v0.5.0 is out (you have v0.4.0). Run `sudo recreate update` to get it." (the file isn't writable)
- "recreate v0.5.0 is out (you have v0.4.0). Update it with the package manager you installed it with."
- "… but it couldn't be installed automatically. Run `recreate update` to try again."

**Opt out**: `recreate update --auto=off` → "Automatic updates are off. Run `recreate update` to update by hand." (`--auto=on` turns them back on.)

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| UPD-1 | The latest version is read from the latest release. Versions are compared by number (`v1.10.0` > `v1.9.9`; pre-release suffixes are ignored) | |
| UPD-2 | Downloads are checked against the release's published SHA-256 checksums. A mismatch changes nothing | "the download doesn't match the release's checksum, so nothing was changed; try again" |
| UPD-3 | The swap is atomic: write a new file next to the old one, then replace it, keeping the permissions. Symlinked installs update the real file | Running commands are unaffected |
| UPD-4 | Windows: rename the running `.exe` aside, put the new one in place, and clean up the old file on the next run | |
| UPD-5 | `--check` only reports. A development build needs `--force`. `--force` reinstalls even when already current | |
| UPD-6 | No permission → "no permission to replace <path>; run the command again with sudo, or reinstall" | |
| UPD-7 | Automatic updates run at most **once every 24 hours**, in the background while a command runs | |
| UPD-8 | After the command finishes, wait at most **3 seconds** for a background update. If it isn't done, exit anyway with nothing written, and try again next time | Commands are never noticeably slower |
| UPD-9 | A failed check (offline) doesn't count as a check, so the next command retries | |
| UPD-10 | Install paths owned by a package manager (Homebrew, Linuxbrew, Scoop, winget, Nix) and unwritable folders → notify only | |
| UPD-11 | Automatic updates are off for development builds, when `CI` is set, with `RECREATE_DISABLE_AUTOUPDATE=1`, and after `--auto=off` (saved in the user's config folder) | |
| UPD-12 | `update`, `version`, `help` and `logout` never trigger an automatic update | |
| UPD-13 | Messages from automatic updates go to stderr, so scripts reading stdout aren't affected | |

## Edge cases

- Two commands run at the same time: both may download, but the atomic swap keeps the file valid.
- A release without a build for this OS and CPU: "the latest release has no build for <os>/<arch>".

## Metrics

- Share of syncing clients on the latest version (from the CLI version sent with each run).
