use crate::{fake::FakePlatform, support::*, views::Counter};

pub fn run() -> Check {
    let log = Log::default();
    let (width, height) = (random(300, 900) as f32, random(300, 900) as f32);
    let new_size = size(px(width), px(height));

    step("open a window whose view observes its bounds");
    step(format!(
        "window.resize({width}, {height}): this platform calls on_resize before returning"
    ));
    let platform = FakePlatform::new();
    let in_app = log.clone();
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let log = in_app;
        let bounds = log.clone();
        let window = cx.open_window(WindowOptions::default(), |window, cx| {
            cx.new(|cx| {
                cx.observe_window_bounds(window, move |_, window, _| {
                    bounds.add(format!("observed {:?}", window.viewport_size()))
                })
                .detach();
                Counter::new(0, &Log::default())
            })
        });
        let Ok(window) = window else {
            return log.add("open_window failed");
        };
        let _ = window.update(cx, |_, window, _| {
            window.resize(new_size);
            log.add("resize returned");
        });
        log.add("closure ends");
    });
    let want = vec![
        "resize returned".to_string(),
        "closure ends".into(),
        format!("observed {new_size:?}"),
    ];
    expect("the order", log.take(), want)?;

    step("a view closes its own window while handling a resize");
    let platform = FakePlatform::new();
    let in_app = log.clone();
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let log = in_app;
        let _ = cx.open_window(WindowOptions::default(), |window, cx| {
            cx.new(|cx| {
                cx.observe_window_bounds(window, |_, window, _| window.remove_window())
                    .detach();
                cx.on_release(move |_, _| log.add("view released")).detach();
                Counter::new(0, &Log::default())
            })
        });
    });
    let window = platform.window(0)?;
    window.set_size(new_size, 1.)?;
    expect("the log", log.take(), lines(["view released"]))?;
    expect(
        "the platform window was dropped",
        window.0.borrow().closed,
        true,
    )?;

    step("cx.quit() on a platform that calls on_quit before `quit` returns");
    let platform = FakePlatform::new();
    platform.quits_at_once.set(true);
    let in_app = log.clone();
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let log = in_app;
        let released = log.clone();
        let _ = cx.open_window(WindowOptions::default(), |_, cx| {
            cx.new(|cx| {
                cx.on_release(move |_, _| released.add("view released"))
                    .detach();
                Counter::new(0, &Log::default())
            })
        });
        cx.quit();
        log.add("quit returned");
    });
    expect(
        "the order",
        log.take(),
        lines(["quit returned", "view released"]),
    )?;
    expect(
        "the platform window was dropped",
        platform.window(0)?.0.borrow().closed,
        true,
    )
}
