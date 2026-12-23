use crate::{support::*, views::Counter};

pub fn run() -> Check {
    let mut cx = TestAppContext::single();
    let log = Log::default();
    let (width, height) = (random(300, 900) as f32, random(300, 900) as f32);
    let new_size = size(px(width), px(height));

    step("open a 200 x 200 window whose view observes its bounds");
    let bounds = log.clone();
    let window = cx.open_window(size(px(200.), px(200.)), |window, cx| {
        cx.observe_window_bounds(window, move |view: &mut Counter, window, _| {
            view.value += 1;
            bounds.add(format!(
                "{:?} at {}x",
                window.viewport_size(),
                window.scale_factor()
            ))
        })
        .detach();
        Counter::new(0, &Log::default())
    });
    let mut visual = VisualTestContext::from_window(window.into(), &cx);
    let scale = visual.update(|window, _| window.scale_factor());
    expect("window.scale_factor() of a headless window", scale, 2.)?;

    step(format!("simulate_resize({width}, {height})"));
    visual.simulate_resize(new_size);
    expect("the log", log.take(), vec![format!("{new_size:?} at 2x")])?;
    let seen = visual.update(|window, _| window.viewport_size());
    expect("window.viewport_size()", seen, new_size)?;

    step("simulate_scale_factor_change(1.25)");
    visual.simulate_scale_factor_change(1.25);
    expect(
        "the log",
        log.take(),
        vec![format!("{new_size:?} at 1.25x")],
    )?;
    let calls = cx.update(|cx| window.update(cx, |view, _, _| view.value).ok());
    expect("how often the view was told", calls, Some(2))
}
