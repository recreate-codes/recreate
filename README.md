# re:Create

Learn how software works by building it yourself. Pick a system, write it from
scratch in your language, one small stage at a time. Tests run on the learner's
own computer, in Docker, driven by the `recreate` CLI.

## How it fits together

| Part | Where | Hosted on |
| --- | --- | --- |
| Stage pages (MDX) | `challenges/<id>/stages/*.mdx` | Cloudflare Workers static assets, via `site/` |
| Tester | `challenges/<id>/tester/` (Go) | GitHub Releases, one Linux binary per CPU type |
| Starter templates | `challenges/<id>/templates/<lang>/` | GitHub Releases, one tarball per language |
| CLI | `cli/` (Go) | GitHub Releases |
| Language toolchains | each template's `Dockerfile` | Docker Hub official images |

`recreate init kv` asks for a language (or takes `--language python`), downloads the template, tester and stage list from the
latest release, creates `recreate-kv-python/`, and makes the first git commit.
`recreate test` builds the project's `Dockerfile`, runs the tester in a container
with no network, and unlocks the next stage when every stage so far passes.
Progress lives in the project's `recreate.toml`.

## Develop

Needs Go 1.27.5+, Node 22+ and Docker.

```sh
./scripts/package.sh     # build everything a release needs into dist/
./scripts/e2e.sh         # init + test every reference solution through every stage
./scripts/check-real-redis.sh   # run the redis tester against real Redis 8

cd site && npm install && npm run dev   # the stage site on http://localhost:4321
```

Try the CLI against your local build:

```sh
export RECREATE_RELEASE_URL="file://$PWD/dist"
./dist/recreate-$(go env GOOS)-$(go env GOARCH) init kv --language python /tmp/try-kv
```

## Release and deploy

- **Site:** every push to `main` that touches `site/` or `challenges/` deploys to
  Cloudflare. Set repo secrets `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`,
  and repo variable `SITE_URL` (for example `https://recreate.example.workers.dev`).
- **CLI, testers, templates:** push a tag like `v0.1.0`. The release workflow runs
  the end-to-end check and publishes a GitHub Release. The repo must be public so
  learners can download release files without signing in.

## Add a challenge

1. `challenges/<id>/challenge.mdx` and `stages/NN-slug.mdx` (frontmatter: `title`, `order`, `slug`).
2. A Go tester in `challenges/<id>/tester/` that runs stages 1..`RECREATE_STAGE` and
   supports `--list-json`. Stage slugs must match the MDX slugs.
3. A template per language under `templates/`, and a reference solution under
   `solutions/` for at least one language. `e2e.sh` checks every solution there is.

## Challenges

- `kv`: a small key-value server in 8 stages.
- `redis`: the full Redis course in 13 modules and 124 stages, from `PING` to
  replication. The tester passes against real Redis 8, and the Go solution passes every
  stage. Set `RECREATE_ONLY=<n>` when running the redis tester to run just one stage.
