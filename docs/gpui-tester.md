# The GPUI (`gpui`) challenge and its tester

Source: `challenges/gpui/tester/`, `challenges/gpui/stages/*.mdx`, `justfile`.

The learner builds a UI library with GPUI's API, around an app that is on the screen from the first
stage. Rust only.

**In progress.** Module 1 of 8 exists (6 stages). Each module starts with something the app can't do yet, and
ends with something new on the screen:

| Module | What the learner sees at the end |
| --- | --- |
| 1. A counter on the screen | Click the window and the count goes up |
| 2. A real button | A rounded button in the middle that reacts to the mouse |
| 3. Two counters and a total | Click either counter and the total follows |
| 4. Add and remove counters | A list that grows, shrinks and scrolls |
| 5. Name your counters | Type a name, press Tab, use a shortcut |
| 6. A counter that ticks | One counts by itself, and stops when it is removed |
| 7. Run it without a screen | The same app clicked through in a fast test, with no window |
| 8. Draw with the GPU | The same app, drawn by the GPU |

An earlier version began with the entity and platform model. Its 26 stages are in the git history, up to
commit `3fca9a6`, and are material for modules 3, 4 and 7.

## The API never changes

What an app writes in module 1 has to compile and behave the same after module 8, and with the real `gpui`
crate. So the starter code already has every type that a GPUI app names (`App`, `Window`, `Entity`, `Context`, `Task`),
in the smallest form that works. Later stages change what is inside.

Simplifications an app doesn't notice, and in which module they end:

| Now | In GPUI | Until |
| --- | --- | --- |
| Methods of `Div` | Methods of traits such as `Styled` | 2 |
| `child` takes a string, once | Any element, many times | 2 |
| `id` returns a `Div` | A `Stateful<Div>`, the only one with `on_click` | 2 |
| `Entity` is a shared pointer | A handle to a value that the `App` owns | 3 |
| Listeners keep their view alive | They hold it weakly | 4 |
| `Task` does nothing | It can be awaited and dropped | 6 |
| `winit` is inside `gpui` | Each system's code is behind `Platform`, in `gpui_platform` | 7 |
| Pixels are drawn on the CPU, with `softbuffer` | The GPU draws a `Scene` | 8 |

## The learner's project

| Path | Contents |
| --- | --- |
| `app/` | The library, crate `gpui`. The learner works here. |
| `counter/main.rs` | The app. `cargo run` starts it. Each stage uncomments a line. |
| `gpui_platform/` | Only `application()`, because GPUI has it in this crate |
| `fonts/` | IBM Plex Sans, so text looks the same everywhere |

The `Dockerfile` compiles the dependencies into the image, since tests have no network. The CLI names the image
after the `Dockerfile` alone, so a new dependency in the template also needs a change there.

## The tester

| File | Contents |
| --- | --- |
| `main.go` | Stage table, env handling |
| `stages.go` | What the tester does in each stage, and what it expects |
| `screen.go` | The virtual screen: pixels, mouse, close button |
| `program.go` | A running app: its window and what it prints |
| `build.go` | Compiles the apps, and finds the stage at fault if they don't compile |
| `checks/<slug>.rs` | The app of each stage |

The tester plays the user. It starts Xvfb, which is an X11 display in memory, runs each stage's app on it, reads
the window's pixels, and moves the mouse with the XTEST extension. Colors, texts and counts are random and reach
the app through environment variables.

If the apps don't compile, a stage uses something the crate doesn't have. The compiler's errors name the first
stage at fault. Stages before it still run, and then its first three errors are shown.

Output: `>` is what the tester does, `<` is what it saw, and `[your code]` is anything the learner's crate prints. After a
failure, the window is saved as `.recreate/window.png`, and `RECREATE_SEED` repeats the random values.

## Checking against the real crate

`just check-real-gpui` runs all stages against a pinned commit of `zed-industries/gpui`, in the same virtual
screen. GPUI draws with a GPU driver that runs on the CPU (lavapipe). So checks may not depend on exact
pixels: letters look a little different there. One expectation is left out: GPUI draws after every click on an
element with a listener, so it can't show that a view without `notify` stays the same.

## Writing a stage

- **Something new on the screen in every stage**, or at least in the terminal. The page starts with the lines the app
  gains and what the learner will see.
- **One new idea per stage.** If a solution needs more than about 100 new lines, look for a split.
- **No type appears first in a signature.** Before "What to do", the page shows a problem the learner can't
  solve with what they have, then the type that solves it.
- Show how to call a crate the learner doesn't know. They're here to build a UI library, not to read the
  documentation of winit.

## Adding a stage

1. Add a row to `stages` in `main.go`, a function in `stages.go` and an app `checks/<slug>.rs`.
2. Add the page `challenges/gpui/stages/NNN-<slug>.mdx`, with every new public name and signature.
3. In `recreate-pro/solutions/gpui/rust`, copy `app/` to `stages/NNN-<slug>` of the stage it solves
   now, then extend `app/` for the new stage. Write `editorials/gpui/<slug>.md`. A fix to an old
   stage has to go into every later copy as well.
4. Break the solution on purpose and check that the new stage, and not a later one, catches it.
5. Run `just check-real-gpui`.
