use crate::{support::*, views::Counter};

pub fn run() -> Check {
    let mut cx = TestAppContext::single();
    let renders = Log::default();
    let (width, height) = (random(200, 900) as f32, random(200, 900) as f32);
    let n = random(1, 99);

    step(format!(
        "open a {width} x {height} window that shows Counter({n})"
    ));
    let window = cx.open_window(size(px(width), px(height)), |_, _| {
        Counter::new(n, &renders)
    });
    expect("renders", renders.take(), vec![format!("render {n}")])?;
    let seen = cx.update(|cx| {
        window
            .update(cx, |view, window, _| {
                (view.value, window.viewport_size(), window.scale_factor())
            })
            .ok()
    });
    let want = (n, size(px(width), px(height)), 2.);
    expect("its counter, size and scale factor", seen, Some(want))?;

    step("add_window opens a window as big as the display");
    let second = cx.add_window(|_, _| Counter::new(0, &renders));
    let seen = cx.update(|cx| {
        second
            .update(cx, |_, window, _| window.viewport_size())
            .ok()
    });
    let display = size(px(1920.), px(1080.));
    expect("window.viewport_size()", seen, Some(display))?;
    expect("cx.windows().len()", cx.update(|cx| cx.windows().len()), 2)
}
