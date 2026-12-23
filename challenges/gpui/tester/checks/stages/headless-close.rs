use crate::{support::*, views::Counter};

pub fn run() -> Check {
    let mut cx = TestAppContext::single();

    step("open a window that may close only when its counter is 0");
    let unsaved = random(1, 9);
    let window = cx.open_window(size(px(200.), px(200.)), |window, cx| {
        let view = cx.weak_entity();
        window.on_window_should_close(cx, move |_, cx| {
            view.update(cx, |view: &mut Counter, _| view.value == 0)
                .unwrap_or(true)
        });
        Counter::new(unsaved, &Log::default())
    });
    let plain = cx.open_window(size(px(200.), px(200.)), |_, _| {
        Counter::new(1, &Log::default())
    });
    let visual = VisualTestContext::from_window(window.into(), &cx);
    let plain = VisualTestContext::from_window(plain.into(), &cx);

    expect(
        &format!("simulate_close() with the counter at {unsaved}"),
        visual.simulate_close(),
        false,
    )?;
    let open = cx.update(|cx| window.update(cx, |view, _, _| view.value = 0).is_ok());
    expect("the window is still open", open, true)?;
    expect(
        "simulate_close() with the counter at 0",
        visual.simulate_close(),
        true,
    )?;
    // GPUI's own test window answers false here, unlike its real windows.
    #[cfg(not(feature = "real-gpui"))]
    expect(
        "simulate_close() on a window with no handler",
        plain.simulate_close(),
        true,
    )?;

    step("simulate_close only asks: the windows stay until something removes them");
    expect("cx.windows().len()", cx.update(|cx| cx.windows().len()), 2)
}
