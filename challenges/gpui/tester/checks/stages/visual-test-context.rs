use crate::{support::*, views::Counter};

pub fn run() -> Check {
    let mut cx = TestAppContext::single();
    let unused = Log::default();
    let (width, height) = (random(200, 900) as f32, random(200, 900) as f32);
    let (title, other_title) = (word(), word());

    step("open two windows, and look at the first through a VisualTestContext");
    let first = cx.open_window(size(px(width), px(height)), |_, _| Counter::new(0, &unused));
    let second = cx.add_window(|_, _| Counter::new(0, &unused));
    let mut one = VisualTestContext::from_window(first.into(), &cx);
    let mut two = VisualTestContext::from_window(second.into(), &cx);
    let seen = one.update(|window, _| window.viewport_size());
    expect("window.viewport_size()", seen, size(px(width), px(height)))?;

    step(format!("call them {title:?} and {other_title:?}"));
    one.update(|window, _| window.set_window_title(&title));
    two.update(|window, _| window.set_window_title(&other_title));
    expect(
        "the first's window_title()",
        one.window_title(),
        Some(title),
    )?;
    let seen = two.window_title();
    expect("the second's window_title()", seen, Some(other_title))?;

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
