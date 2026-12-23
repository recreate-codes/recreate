use crate::{support::*, views::Counter};

pub fn run() -> Check {
    let mut cx = TestAppContext::single();
    let renders = Log::default();
    let (width, height) = (random(200, 900) as f32, random(200, 900) as f32);
    let (n, title) = (random(1, 99), word());

    step(format!(
        "open a {width} x {height} window that shows Counter({n})"
    ));
    let window = cx.open_window(size(px(width), px(height)), |_, _| {
        Counter::new(n, &renders)
    });
    expect("renders", renders.take(), vec![format!("render {n}")])?;
    let value = cx.update(|cx| window.update(cx, |view, _, _| view.value).ok());
    expect("window.update(..)", value, Some(n))?;

    step(format!(
        "VisualTestContext::from_window: read its size, and call it {title:?}"
    ));
    let mut visual = VisualTestContext::from_window(window.into(), &cx);
    let seen = visual.update(|window, _| {
        window.set_window_title(&title);
        window.viewport_size()
    });
    expect("window.viewport_size()", seen, size(px(width), px(height)))?;
    expect("visual.window_title()", visual.window_title(), Some(title))?;

    step("add_window opens a window as big as the display");
    let second = cx.add_window(|_, _| Counter::new(0, &renders));
    let mut other = VisualTestContext::from_window(second.into(), &cx);
    let seen = other.update(|window, _| window.viewport_size());
    expect("window.viewport_size()", seen, size(px(1920.), px(1080.)))?;
    expect("cx.windows().len()", cx.update(|cx| cx.windows().len()), 2)?;

    step("remove the second window");
    let removed = cx.update(|cx| {
        second
            .update(cx, |_, window, _| window.remove_window())
            .is_ok()
    });
    expect("window.update(..).is_ok()", removed, true)?;
    expect("cx.windows().len()", cx.update(|cx| cx.windows().len()), 1)?;
    let gone = cx.update(|cx| second.update(cx, |_, _, _| ()).is_err());
    expect("updating it again fails", gone, true)
}
