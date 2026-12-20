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
Progress lives in the project's `recreate.toml`. Learners who sign in also sync
it to their account (see below).

## Accounts and progress sync

Signing in is optional. Learners sign in on the site with GitHub, then run
`recreate login` once. After that, every `recreate test` sends the challenge,
language, stage and pass or fail (never code) to `POST /api/runs`, and the site
shows ticks on the project page, progress in the catalog, and a dashboard.

| Part | Where |
| --- | --- |
| API (sign-in, device login, runs, progress, settings) | `site/worker/index.ts`, a Worker that runs only for `/api/*` and `/auth/*` |
| Database | Cloudflare D1, tables in `site/migrations/` |
| Pages | `signin`, `activate`, `dashboard`, `settings` in `site/src/pages/`; browser code in `site/src/lib/account.ts` |
| CLI | `recreate login`, `logout`, `whoami` in `cli/account.go`; run upload and offline queue in `cli/sync.go` |

Each project folder gets a random `id` in `recreate.toml`, so the same challenge
in two languages is tracked separately. Runs that can't be sent wait in
`.recreate/pending-runs.json` and go with the next run. The CLI keeps its token
in `~/.config/recreate/credentials.json` (mode 600); the server stores only hashes.

Run it locally with a fake GitHub user:

```sh
cd site
cp .dev.vars.example .dev.vars          # turns on /auth/dev?login=<name>
npm run dev:worker                      # site + API on http://localhost:8787
npm run test:api                        # in another terminal: checks the API end to end
```

Then open `http://localhost:8787/auth/dev?login=me`, and point the CLI at it with
`RECREATE_SITE_URL=http://localhost:8787 recreate login`.

One-time production setup:

1. `cd site && npx wrangler d1 create recreate`, and put the printed id in
   `wrangler.jsonc` as `database_id`.
2. Create a GitHub OAuth app (GitHub → Settings → Developer settings → OAuth Apps).
   Homepage URL: your `SITE_URL`. Callback URL: `SITE_URL/auth/github/callback`.
3. Put its client id in `wrangler.jsonc` as `GITHUB_CLIENT_ID`, and its secret in
   with `npx wrangler secret put GITHUB_CLIENT_SECRET`.
4. Push to `main`. The deploy workflow applies migrations, then deploys.

The CLI must be built with `-X main.siteURL=` set to the same site (the release
workflow does this from `SITE_URL`), because that's where it logs in and syncs.

## Develop

Needs Go 1.27.5+, Node 22+ and Docker.

```sh
./scripts/package.sh     # build everything a release needs into dist/
./scripts/e2e.sh         # init + test every reference solution through every stage
./scripts/check-real-redis.sh   # run the kv tester against real Redis 8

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

- `kv`: the full Redis course in 13 modules and 124 stages, from `PING` to
  replication. The tester passes against real Redis 8, and the Go solution passes every
  stage. Set `RECREATE_ONLY=<n>` when running the tester to run just one stage.
