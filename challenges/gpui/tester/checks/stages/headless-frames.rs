use crate::{support::*, views::Counter};

pub fn run() -> Check {
    let mut cx = TestAppContext::single();
    let (first_log, second_log) = (Log::default(), Log::default());
    let n = random(10, 99);

    step("open two windows");
    let first = cx.open_window(size(px(200.), px(200.)), |_, _| Counter::new(0, &first_log));
    let second = cx.open_window(size(px(200.), px(200.)), |_, _| {
        Counter::new(0, &second_log)
    });
    settle(&cx);
    first_log.take();
    second_log.take();
    expect("cx.run_frame() with nothing to draw", cx.run_frame(), false)?;

    let set = |cx: &TestAppContext, value: i64| {
        cx.update(|cx| {
            let _ = first.update(cx, |view, _, cx| {
                view.value = value;
                cx.notify();
            });
        })
    };
    step(format!(
        "set the first window's counter to {n}, then {} and notify each time",
        n + 1
    ));
    set(&cx, n);
    set(&cx, n + 1);
    expect("renders before the frame", first_log.take(), vec![])?;
    expect("cx.run_frame()", cx.run_frame(), true)?;
    expect(
        "renders of the first window",
        first_log.take(),
        vec![format!("render {}", n + 1)],
    )?;
    expect("renders of the second window", second_log.take(), vec![])?;
    settle(&cx);
    expect("cx.run_frame() with nothing to draw", cx.run_frame(), false)?;
    expect("renders since", first_log.take(), vec![])?;

    step("resize the second window");
    let visual = VisualTestContext::from_window(second.into(), &cx);
    visual.simulate_resize(size(px(400.), px(400.)));
    expect("cx.run_frame()", cx.run_frame(), true)?;
    expect("renders of the first window", first_log.take(), vec![])?;
    expect(
        "renders of the second window",
        second_log.take(),
        lines(["render 0"]),
    )
}

/// A window may ask for a few more frames after it changed. They draw nothing.
fn settle(cx: &TestAppContext) {
    for _ in 0..4 {
        cx.run_frame();
    }
}
