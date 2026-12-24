<div align="center">

<a href="https://recreate.codes"><img src="site/public/favicon.svg" alt="re:Create logo" width="112" height="112"></a>

# re:Create

**Learn how software works by building it yourself.**

Pick a system and write it from scratch, one small stage at a time.<br>
Tests run on your own computer.

[![CI](https://github.com/recreate-codes/recreate/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/recreate-codes/recreate/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/recreate-codes/recreate)](https://github.com/recreate-codes/recreate/releases/latest)

[Website](https://recreate.codes) · [Challenges](https://recreate.codes/catalog/) · [Install](https://recreate.codes/install/) · [Contributing](CONTRIBUTING.md)

</div>

## Quick start

You need [Docker](https://docs.docker.com/get-started/get-docker/). Your language's
toolchain runs inside it, so there is nothing else to set up.

Install the `recreate` command on macOS or Linux (for Windows, see the
[install page](https://recreate.codes/install/)):

```sh
curl -fsSL https://recreate.codes/install.sh | sh
```

Then start a challenge and run its tests:

```sh
recreate init kv --language python
cd recreate-kv-python
recreate test
```

## Challenges

| Challenge | What you build | Languages | Stages |
| --- | --- | --- | --- |
| [Redis](https://recreate.codes/kv/) (`kv`) | An in-memory data store, from a bare socket to streams, transactions, persistence and replication | Python, Go, Node.js | 124 |
| [GPUI](https://recreate.codes/gpui/) (`gpui`) | The UI framework behind the Zed editor, starting with a counter you can click | Rust | 11, more in progress |

## How it works

1. **Read** the stage on the website. Each one covers a single idea.
2. **Write** the code in your project folder, which is a git repo you own.
3. **Test** it with `recreate test`. When every stage so far passes, the next one unlocks.

Tests run in a Docker container with no network, and `recreate test` never uploads your code.

## Commands

| Command | What it does |
| --- | --- |
| `recreate init <challenge>` | Start a new project |
| `recreate test` | Test your code |
| `recreate login` | Sync your progress to your account |
| `recreate logout` | Forget the login on this computer |
| `recreate whoami` | Show who you're logged in as |
| `recreate submit` | Save your code for a stage you passed (Pro) |
| `recreate update` | Get the latest version now |

The CLI also keeps itself up to date. To turn that off, run `recreate update --auto=off`.

## Free and Pro

Every challenge, the local tests and progress tracking are free, and you don't need an
account to start. [Pro](https://recreate.codes/#pricing) adds written editorials, video
solutions and `recreate submit`.

## Contributing

Fixes and new challenges are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) covers the
local setup, how the parts fit together and how to add a challenge.
