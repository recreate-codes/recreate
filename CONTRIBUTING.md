# Contributing to re:Create

Fixes and new challenges are welcome. Report bugs in
[Issues](https://github.com/recreate-codes/recreate/issues).

- [Set up](#set-up)
- [Add a challenge](#add-a-challenge)
- [How it fits together](#how-it-fits-together)
- [Accounts and progress sync](#accounts-and-progress-sync)
- [Pro](#pro)
- [Release and deploy](#release-and-deploy)
- [First-time production setup](#first-time-production-setup)

## Set up

Needs Go 1.27.5+, Node 22+, Docker and [just](https://just.systems) 1.38+.

```sh
just                    # list the recipes
just package            # build everything a release needs into dist/
just check-real-redis   # run the kv tester against real Redis 8
just check-real-gpui    # run the gpui tester against the real gpui crate

cd site && npm install && npm run dev   # the stage site on http://localhost:4321
```

Try the CLI against your local build:

```sh
just try kv python      # builds, then starts the challenge in try/kv-python
cd try/kv-python
just recreate test      # `just recreate` is your local build of the CLI
```

Before you open a pull request, run what CI runs:

```sh
go vet ./...
go test ./cli/
just package
cd site && npm ci && npm run test:local
```

## Add a challenge

[docs/writing-a-module.md](docs/writing-a-module.md) explains how to plan stages that are fun to work through.

1. `challenges/<id>/challenge.mdx` and `stages/NN-slug.mdx` (frontmatter: `title`, `order`, `slug`).
2. A Go tester in `challenges/<id>/tester/` that runs stages 1..`RECREATE_STAGE` and
   supports `--list-json`. Stage slugs must match the MDX slugs.
3. A template per language under `templates/`, and a reference solution in the
   private repo at `recreate-pro/solutions/<id>/<language>/` for at least one
   language.

Notes on the current challenges:

- `kv`: the tester passes against real Redis 8. Set `RECREATE_ONLY=<n>`
  when running the tester to run just one stage.
- `gpui`: in progress, with the first 3 of 8 modules written. The tester runs small apps on a
  virtual screen, and looks at their pixels. See [docs/gpui-tester.md](docs/gpui-tester.md).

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
it to their account (see [Accounts and progress sync](#accounts-and-progress-sync)).

`recreate update` replaces the CLI with the latest release's build for the
computer it runs on. It reads `version.txt` from the latest release, checks the
download against `checksums.txt`, and swaps the file in place (`--check` only
reports; `--force` also replaces a `dev` build).

The CLI also updates itself, like Claude Code. At most once a day, while any
command runs, it checks the latest release in the background, downloads and
verifies a newer build and swaps the file; the new version runs next time
(`cli/autoupdate.go`). Where it can't replace the file (needs sudo, or Homebrew,
Scoop or Nix owns it) it only prints that an update is out. It's off for `dev`
builds, when `CI` is set, with `RECREATE_DISABLE_AUTOUPDATE=1`, and after
`recreate update --auto=off` (saved in `~/.config/recreate/settings.json`).

## Accounts and progress sync

Signing in is optional. Learners sign in on the site with GitHub, then run
`recreate login` once. After that, every `recreate test` sends the challenge,
language, stage and pass or fail (never code) to `POST /api/runs`, and the site
shows ticks on the project page, progress in the catalog, and a dashboard.

| Part | Where |
| --- | --- |
| API (sign-in, device login, runs, progress, settings) | `site/worker/index.ts`, a Worker that runs only for `/api/*`, `/auth/*` and `/billing/checkout` |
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

## Pro

Everything above stays free. Pro adds a written editorial and a video for each
stage, and `recreate submit`. Plans: Monthly, Yearly (subscriptions) and Lifetime
(one payment), all through Stripe Checkout; learners manage or cancel in Stripe's
Billing Portal from Settings.

| Part | Where |
| --- | --- |
| Checkout, portal, webhook, plan | `site/worker/billing.ts`; a small Stripe client in `site/worker/stripe.ts` |
| Editorials, video links, submissions | `site/worker/pro.ts` |
| Paid content | R2 bucket `recreate-pro` (editorials and submissions) and Cloudflare Stream (videos, signed URLs) |
| Reference solutions and editorial sources | the private `recreate-pro` repo, next to this one |
| Pages | `billing/success`, the Plan box in `settings`, the Solution section on stage pages, `submission` |
| CLI | `recreate submit` in `cli/submit.go`; `whoami` shows the plan |

Stripe is the source of truth. Each webhook makes the Worker re-read the
subscription from Stripe and recompute `users.plan`, so late or repeated events
can't leave a wrong plan. A subscription that is `active`, `trialing` or
`past_due` (renewal failed, Stripe retrying) gives Pro; cancelling keeps Pro to
the end of the paid period. Pro checks happen only in the Worker: no paid
content is in `dist/` or this repo.

Test it all locally with a fake Stripe (no account or network needed):

```sh
cd site && npm run test:local   # its own Worker, database and R2, then every API check
```

By hand: `npm run dev:worker`, then `/auth/dev?login=me&plan=pro` signs in a
Pro test user. To try real Stripe test mode, put `STRIPE_SECRET_KEY=sk_test_...`,
the price ids and `STRIPE_WEBHOOK_SECRET` in `.dev.vars` and run
`stripe listen --forward-to localhost:8787/api/stripe/webhook`.

## Release and deploy

- **Site:** every push to `main` that touches `site/` or `challenges/` deploys to
  Cloudflare. Set repo secrets `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID`,
  and repo variable `SITE_URL` (for example `https://recreate.example.workers.dev`).
- **CLI, testers, templates:** push a tag like `v0.1.0`. The release workflow builds
  the files and publishes a GitHub Release. The repo must be public so learners can
  download release files without signing in.

## First-time production setup

Only needed to host your own copy of the site.

### Accounts

1. `cd site && npx wrangler d1 create recreate`, and put the printed id in
   `wrangler.jsonc` as `database_id`.
2. Create a GitHub OAuth app (GitHub → Settings → Developer settings → OAuth Apps).
   Homepage URL: your `SITE_URL`. Callback URL: `SITE_URL/auth/github/callback`.
3. Put its client id in `wrangler.jsonc` as `GITHUB_CLIENT_ID`, and its secret in
   with `npx wrangler secret put GITHUB_CLIENT_SECRET`.
4. Push to `main`. The deploy workflow applies migrations, then deploys.

The CLI must be built with `-X main.siteURL=` set to the same site (the release
workflow does this from `SITE_URL`), because that's where it logs in and syncs.

### Pro

1. In Stripe, create a product "re:Create Pro" with three prices: $14 monthly,
   $135 yearly, $250 one-time. Put their `price_...` ids in `wrangler.jsonc`
   (`STRIPE_PRICE_MONTHLY`, `_YEARLY`, `_LIFETIME`).
2. Stripe → Settings → Billing → Customer portal: allow updating payment
   methods, cancelling (at period end), and switching between the Monthly and
   Yearly prices. Turn on invoice history.
3. Stripe → Developers → Webhooks: endpoint `SITE_URL/api/stripe/webhook`, events
   `checkout.session.completed`, `checkout.session.async_payment_succeeded`,
   `customer.subscription.created`, `.updated`, `.deleted`, `.paused`, `.resumed`,
   `invoice.paid`, `invoice.payment_failed`, `charge.refunded`,
   `charge.dispute.created`, `charge.dispute.closed`.
4. `npx wrangler secret put STRIPE_SECRET_KEY` and `STRIPE_WEBHOOK_SECRET`
   (the endpoint's `whsec_...`). Set `STRIPE_AUTOMATIC_TAX` to `"1"` to use Stripe Tax.
5. `npx wrangler r2 bucket create recreate-pro`. The Cloudflare API token used by
   the deploy workflow needs R2 edit access too.
6. Cloudflare Stream: put the customer code in `STREAM_CUSTOMER_CODE`, create a
   signing key (`POST /accounts/<id>/stream/keys`), and store its `id` and `jwk`
   with `wrangler secret put STREAM_KEY_ID` and `STREAM_SIGNING_JWK`. Mark each
   video "Require signed URLs".
7. Push the `recreate-pro` repo to a private GitHub repo, add a read-only deploy
   key, and set repo variable `PRO_REPO` (owner/name) and secret `PRO_DEPLOY_KEY`
   here. The deploy workflow checks it out and uploads the editorials to R2.
   After changing only editorials, run the "Deploy site" workflow by hand.
