use crate::{
    fake::{FakePlatform, FakeWindow},
    support::*,
    views::Counter,
};

pub fn run() -> Check {
    let platform = FakePlatform::new();
    let log = Log::default();
    let (width, height) = (random(300, 600) as f32, random(300, 600) as f32);

    step("open two windows; the first view observes its window's bounds");
    let in_app = log.clone();
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let log = in_app;
        let options = || WindowOptions {
            size: size(px(100.), px(100.)),
            ..Default::default()
        };
        let first = log.clone();
        let _ = cx.open_window(options(), move |window, cx| {
            let decision = first.clone();
            window.on_window_should_close(cx, move |window, _| {
                let big = window.viewport_size().width > px(200.);
                decision.add(format!("may close: {big}"));
                big
            });
            cx.new(|cx| {
                let bounds = first.clone();
                cx.observe_window_bounds(window, move |_, window, _| {
                    bounds.add(format!(
                        "{:?} at {}x",
                        window.viewport_size(),
                        window.scale_factor()
                    ))
                })
                .detach();
                let released = first.clone();
                cx.on_release(move |_, _| released.add("first view released"))
                    .detach();
                Counter::new(1, &Log::default())
            })
        });
        let _ = cx.open_window(options(), |_, cx| {
            cx.new(|_| Counter::new(2, &Log::default()))
        });
    });
    let window: FakeWindow = platform.window(0)?;
    let second = platform.window(1)?;

    step("the user clicks the close button of the small first window");
    expect("the app's answer", window.ask_to_close()?, false)?;
    expect("the log", log.take(), lines(["may close: false"]))?;

    step(format!(
        "the user resizes the first window to {width} x {height}"
    ));
    window.set_size(size(px(width), px(height)), 1.5)?;
    expect(
        "the log",
        log.take(),
        vec![format!("{:?} at 1.5x", size(px(width), px(height)))],
    )?;

    step("the window moves to a display with a scale factor of 2, then the second window resizes");
    window.set_size(size(px(width), px(height)), 2.)?;
    second.set_size(size(px(50.), px(50.)), 1.)?;
    expect(
        "the log",
        log.take(),
        vec![format!("{:?} at 2x", size(px(width), px(height)))],
    )?;

    step("the user clicks both close buttons");
    expect("the first window's answer", window.ask_to_close()?, true)?;
    expect(
        "the second window's answer (it never set a handler)",
        second.ask_to_close()?,
        true,
    )?;
    expect("the log", log.take(), lines(["may close: true"]))?;

    step("the system closes the first window");
    window.close()?;
    expect("the log", log.take(), lines(["first view released"]))?;
    expect(
        "the first platform window was dropped",
        window.0.borrow().closed,
        true,
    )?;
    expect(
        "the second platform window was dropped",
        second.0.borrow().closed,
        false,
    )
}
