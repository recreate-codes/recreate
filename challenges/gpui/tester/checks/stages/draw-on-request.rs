use std::{cell::RefCell, rc::Rc};

use crate::{fake::FakePlatform, support::*, views::Counter};

pub fn run() -> Check {
    let platform = FakePlatform::new();
    let renders = Log::default();
    let n = random(10, 99);

    step("open a window; a timer-like callback can change its counter later");
    let slot: Rc<RefCell<Option<WindowHandle<Counter>>>> = Rc::default();
    let (out, log) = (slot.clone(), renders.clone());
    // The tester changes the counter by resizing a second, invisible window:
    // that is the only way in from outside once `run` has returned.
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let window = cx.open_window(WindowOptions::default(), |_, cx| {
            cx.new(|_| Counter::new(0, &log))
        });
        let Ok(window) = window else { return };
        out.replace(Some(window));
        let _ = cx.open_window(WindowOptions::default(), |remote, cx| {
            cx.new(|cx| {
                cx.observe_window_bounds(remote, move |_, remote, cx| {
                    let value = f32::from(remote.viewport_size().width) as i64;
                    let notify = remote.scale_factor() == 1.;
                    let _ = window.update(cx, |view, _, cx| {
                        view.value = value;
                        if notify {
                            cx.notify();
                        }
                    });
                })
                .detach();
                Counter::new(0, &Log::default())
            })
        });
    });
    let (window, remote) = (platform.window(0)?, platform.window(1)?);
    let set = |value: i64, notify: bool| {
        remote.set_size(size(px(value as f32), px(1.)), if notify { 1. } else { 2. })
    };
    expect("renders while opening", renders.take(), lines(["render 0"]))?;
    expect("a frame is scheduled", window.frame_scheduled(), false)?;

    step(format!("change the counter to {n} and notify"));
    set(n, true)?;
    expect("a frame is scheduled", window.frame_scheduled(), true)?;
    expect(
        "renders before the display refreshes",
        renders.take(),
        vec![],
    )?;
    window.refresh()?;
    expect(
        "renders after it",
        renders.take(),
        vec![format!("render {n}")],
    )?;
    expect("a frame is scheduled", window.frame_scheduled(), false)?;

    step("the display refreshes again, with nothing changed");
    window.refresh()?;
    expect("renders", renders.take(), vec![])?;

    step("change the counter three times before the next refresh");
    for i in 1..=3 {
        set(n + i, true)?;
    }
    window.refresh()?;
    expect("renders", renders.take(), vec![format!("render {}", n + 3)])?;

    step("change the counter without notifying");
    set(5, false)?;
    expect("a frame is scheduled", window.frame_scheduled(), false)?;

    step("the user resizes the window");
    window.set_size(size(px(300.), px(300.)), 1.)?;
    expect("a frame is scheduled", window.frame_scheduled(), true)?;
    window.refresh()?;
    expect("renders", renders.take(), lines(["render 5"]))
}
