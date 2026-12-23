use std::{cell::RefCell, rc::Rc};

use crate::{fake::FakePlatform, support::*, views::Counter};

pub fn run() -> Check {
    let platform = FakePlatform::new();
    let result: Rc<RefCell<Option<Check>>> = Rc::default();
    let (n, m, title) = (random(1, 99), random(100, 199), word());

    step(format!(
        "open two windows, with Counter({n}) and Counter({m})"
    ));
    let (out, fake) = (result.clone(), platform.clone());
    Application::with_platform(platform).run(move |cx: &mut App| {
        let mut check = || -> Check {
            let unused = Log::default();
            let mut open = |cx: &mut App, value| {
                cx.open_window(WindowOptions::default(), |_, cx| {
                    cx.new(|_| Counter::new(value, &unused))
                })
                .map_err(|e| format!("cx.open_window failed: {e}"))
            };
            let first = open(cx, n)?;
            let second = open(cx, m)?;

            step(format!(
                "first.update: add 1 to its counter, and call the window {title:?}"
            ));
            let value = first.update(cx, |view: &mut Counter, window: &mut Window, _| {
                view.value += 1;
                window.set_window_title(&title);
                view.value
            });
            let value = value.map_err(|e| format!("first.update failed: {e}"))?;
            expect("what it returned", value, n + 1)?;
            let seen = fake.window(0)?.0.borrow().title.clone();
            expect("the first platform window's title", seen, title.clone())?;
            let seen = fake.window(1)?.0.borrow().title.clone();
            expect("the second platform window's title", seen, String::new())?;

            step("first.update again, and update the second window inside it");
            let value = first.update(cx, |view, _, cx| {
                let other = second.update(cx, |view, _, _| view.value);
                other.ok().map(|other| view.value + other)
            });
            let value = value.map_err(|e| format!("first.update failed: {e}"))?;
            expect("the sum of both counters", value, Some(n + 1 + m))?;

            step("update the first window inside its own update");
            let inner = first.update(cx, |_, _, cx| first.update(cx, |_, _, _| ()).is_err());
            let inner = inner.map_err(|e| format!("first.update failed: {e}"))?;
            expect("the inner update is an error", inner, true)
        };
        out.replace(Some(check()));
    });
    result
        .take()
        .unwrap_or(Err("Application::run never called its closure".into()))
}
