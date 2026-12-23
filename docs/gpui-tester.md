# The GPUI (`gpui`) challenge and its tester

Source: `challenges/gpui/tester/`, `challenges/gpui/stages/*.mdx`, `justfile`.

The learner builds a UI library whose core doesn't know its platform. Rust only.

**In progress.** Modules 1 to 3 exist (26 stages). Planned after them: Tasks, Views and elements,
Scene, Renderer, Text, Input and actions, Desktop backend, One app everywhere.

## How it differs from `kv`

There is no program to start and no protocol, so the template has no `run.sh`. The learner's
project is a crate named `gpui`, and the tester is a program that uses it.

| File | Contents |
| --- | --- |
| `main.go` | Stage table, env handling |
| `harness.go` | Builds the checks, runs each stage, reads the results |
| `checks/stages/<slug>.rs` | One check per stage: `pub fn run() -> Check` |
| `checks/support.rs` | Logging, `expect`, random values |
| `checks/fake.rs` | The tester's own `Platform`, which the learner's core has never seen |
| `checks/views.rs` | A view that logs its renders |

The Rust files are embedded in the Go binary, so the release files stay the same as for `kv`.

### Run loop

1. Run the project's `build.sh`, so errors in the learner's own code show first.
2. Write a Rust program with the checks for stages 1 to N, with the learner's crate as its only
   dependency, and compile it offline.
3. If it doesn't compile, a stage uses something the crate doesn't have. Find the first stage at
   fault from the compiler's errors, leave it and later ones out, and compile again.
4. Run each stage in its own process, so a panic or an endless loop (10 s limit) ends only that
   stage. A check passes only if it prints a final line of its own; exit code 0 isn't enough.
5. If step 3 left a stage out, print its first three compiler errors and fail.

Output: `>` is what the check does, `<` is a value that was right, `[your code]` is anything the
learner's crate prints. A failure ends with the `RECREATE_SEED` that repeats its random values.

### The stand-in platform

The starter code has an empty `Platform` trait and a `HeadlessPlatform` that implements it, so an
app has a platform from stage 1. The first stage of module 2 gives the trait methods, and module 3
makes `HeadlessPlatform` work. `App::with_platform` and `HeadlessPlatform` are the only names that apps
in the checks use and GPUI doesn't have. Against the real crate, `new_app()` in `support.rs` uses
`TestAppContext::single()` instead.

### Traits that grow

Later stages add methods to `Platform` and `PlatformWindow`. The tester's platform implements
only the methods up to stage N, and the stage pages ask for a
default body on every added method. So earlier stages still compile when they are rerun, and a
learner can work ahead.

Every stage's slug is a cargo feature, which is on from that stage onwards. Checks and `fake.rs` use
`#[cfg(feature = "open-a-window")]` and the like, so inserting a stage doesn't renumber them.

## Checking against the real crate

Checks marked `real` in the stage table use only GPUI's own API. `just check-real-gpui` runs
those 17 against a pinned commit of `zed-industries/gpui`. It sets `RECREATE_REAL_GPUI`, which
turns on the cargo feature `real-gpui`. One expectation is left out there: GPUI's test window
answers false to `simulate_close` when there is no handler, while its real windows close.

## Writing a stage

- **One new idea per stage.** If a solution needs more than about 100 new lines, look for a split.
- **No type appears first in a signature.** Before "What to do", the page shows a problem the learner can't
  solve with what they have, then the type that solves it, with its fields. `Context` in stage 4 is the
  example to follow.
- Explain the less common Rust it takes, such as `PhantomData`, `dyn Any` or `Deref`, where it's first needed.

## Adding a stage

1. Add a row to `stages` in `main.go` and a `checks/stages/<slug>.rs`.
2. Add the page `challenges/gpui/stages/NNN-<slug>.mdx`, with every new public name and signature.
3. In `recreate-pro/solutions/gpui/rust`, copy `app/` to `stages/NNN-<slug>` of the stage it solves
   now, then extend `app/` for the new stage. Write `editorials/gpui/<slug>.md`. A fix to an old
   stage has to go into every later copy as well; `just e2e gpui` tests each stage with its own code.
4. Break the solution on purpose and check that the new stage, and not a later one, catches it.
