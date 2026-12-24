# The GPUI (`gpui`) challenge and its tester

Source: `challenges/gpui/tester/`, `challenges/gpui/stages/*.mdx`, `justfile`.

The learner builds a framework with GPUI's names and ideas, around an app that is on the screen from the first
stage. Rust only.

**In progress.** Module 1 of 8 exists (11 stages). Each module starts with something the app can't do yet, and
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

## Small steps

This is what the challenge should feel like, and it wins over being exact:

- **Something new to see or click in every stage**, with as little code as possible. Stage 1 only opens a window:
  closing, drawing and clicks come later, each in a stage of its own.
- **A name appears in the stage that needs it.** `Entity` comes when a click has to change the counter, and `Task` won't come
  before module 6. Until then the starter code doesn't mention it. `WindowEvent::MouseInput` comes in stage 8.
- **GPUI's ideas, not every detail.** Signatures grow when an app needs more. `render(&mut self)` gets its `cx` in stage 9.
- **No ready-made code: hints instead.** Learners write the calls to `winit`, `softbuffer` and `cosmic-text` themselves. What
  they can't guess is in a few `<Hint>` boxes on the page, closed until they open them. The first is a nudge, the last
  is nearly the code. No hint shows the whole stage: that's what the solutions are for.

What is simpler than in GPUI after module 1:

| Now | In GPUI |
| --- | --- |
| `cx.open_window(view)` returns when the window closes | It takes options and a closure, and returns a `Task` at once |
| `cx.new(value)` | `cx.new(\|cx\| value)` |
| Listeners get `(this, cx)` | They get `(this, event, window, cx)` |
| `update(\|this, cx\| ..)` | `update(cx, \|this, cx\| ..)`, because the `App` owns every value |
| `render` returns a `Div` | It returns any element, and gets the window too |
| A box fills the window, has one text, and its text size is 30 | `size_full`, `flex`, `child` and `text_3xl` decide that |
| An entity knows that it changed | The `App` keeps a queue of effects |
| Pixels are drawn on the CPU | The GPU draws a `Scene` |

## The learner's project

| Path | Contents |
| --- | --- |
| `app/` | The framework, crate `gpui`. The learner works here. |
| `counter/main.rs` | The app. `cargo run` starts it. The pages say how it changes. |
| `fonts/` | IBM Plex Sans, so text looks the same everywhere |

The framework uses three crates: `winit` for windows and events, `softbuffer` for pixels, and `cosmic-text` for text.
`Cargo.toml` turns off warnings about unused code and crates, because some of it is only used in a later stage.

The `Dockerfile` compiles the dependencies into the image, since tests have no network. The CLI names the image
after the `Dockerfile` alone, so a new dependency in the template also needs a change there. `build.sh` only compiles
the framework: a counter that is one stage behind doesn't stop the tests.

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

Apps change as the framework grows, and old stages run again in later ones. So a line in `checks/` can say for which stages it
is there, as in `//@4-8` or `//@9+`. The tester writes all apps as they look at the learner's stage.

If they don't compile, the framework doesn't have what the newest stage asks for. The tester then leaves that stage out, writes the
others as they were one stage earlier, and runs those. The newest stage fails with its first three compiler errors.

Output: `>` is what the tester does, `<` is what it saw, and `[your code]` is anything the learner's framework prints. After a
failure, the window is saved as `.recreate/window.png`, and `RECREATE_SEED` repeats the random values.

## Checking against the real crate

`just check-real-gpui` runs all stages against a pinned commit of `zed-industries/gpui`, on the same virtual
screen. Lines that end in `//@real` write the apps with GPUI's own signatures, so what is checked is the behavior.

GPUI draws with a GPU driver that runs on the CPU (lavapipe). So checks may not depend on exact
pixels: letters look a little different there. One expectation is left out: GPUI draws after every click on an
element with a listener, so it can't show that a view without `notify` stays the same.

## Writing a stage

- Start with what the learner will see, with a picture if it looks different from the stage before (`site/public/gpui/`).
- Then show how the app changes, then what to do in the framework.
- **One new idea per stage.** Aim for about 20 new lines, and at most 50.
- Put library calls that nobody can guess into hints, usually 2 to 4, from a nudge to nearly the code. Never the whole stage.
- Show a problem the learner has before the type that solves it.
- Explain the less common Rust it takes in a sentence, where it's first needed: `Box<dyn Fn()>`, `Rc`, `'static`.
- Say "framework", not "UI framework" or "UI library".

## Adding a stage

1. Add a row to `stages` in `main.go`, a function in `stages.go` and an app `checks/<slug>.rs`.
2. Add the page `challenges/gpui/stages/NNN-<slug>.mdx`, with every new public name and signature.
3. In `recreate-pro/solutions/gpui/rust`, copy `app/` to `stages/NNN-<slug>` of the stage it solves
   now, then extend `app/` for the new stage. Write `editorials/gpui/<slug>.md`. A fix to an old
   stage has to go into every later copy as well.
4. Break the solution on purpose and check that the new stage, and not a later one, catches it.
5. Run `just check-real-gpui`.
