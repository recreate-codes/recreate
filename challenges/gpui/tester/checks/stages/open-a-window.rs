use std::{cell::RefCell, rc::Rc};

use crate::{
    fake::{BarePlatform, FakePlatform},
    support::*,
    views::Counter,
};

pub fn run() -> Check {
    let platform = FakePlatform::new();
    let result: Rc<RefCell<Option<Check>>> = Rc::default();
    let title = word();
    let (width, height) = (random(200, 900) as f32, random(200, 900) as f32);
    let n = random(1, 99);

    step(format!("open a {width} x {height} window called {title:?}"));
    let (out, fake) = (result.clone(), platform.clone());
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let check = (|| {
            let unused = Log::default();
            let options = WindowOptions {
                title: title.clone(),
                size: size(px(width), px(height)),
                ..Default::default()
            };
            let mut seen = None;
            let mut root = None;
            let first = cx
                .open_window(options, |window, cx| {
                    seen = Some((window.viewport_size(), window.scale_factor()));
                    let counter = cx.new(|_| Counter::new(n, &unused));
                    root = Some(counter.downgrade());
                    counter
                })
                .map_err(|e| format!("cx.open_window failed: {e}"))?;
            expect(
                "the platform window's title",
                fake.window(0)?.0.borrow().title.clone(),
                title,
            )?;
            expect(
                "size and scale factor that build_root saw",
                seen,
                Some((size(px(width), px(height)), 1.5)),
            )?;

            step("open a second window, then make the platform refuse a third");
            let second = cx
                .open_window(WindowOptions::default(), |_, cx| {
                    cx.new(|_| Counter::new(0, &unused))
                })
                .map_err(|e| format!("cx.open_window failed: {e}"))?;
            fn any(handle: impl Into<AnyWindowHandle>) -> AnyWindowHandle {
                handle.into()
            }
            let (first, second) = (any(first), any(second));
            expect("first == second", first == second, false)?;
            expect("cx.windows().len()", cx.windows().len(), 2)?;
            fake.refuses_windows.set(true);
            let refused = cx.open_window(WindowOptions::default(), |_, cx| {
                cx.new(|_| Counter::new(0, &unused))
            });
            expect("cx.open_window(..).is_err()", refused.is_err(), true)?;
            let open = cx.windows();
            let both = open.len() == 2 && open.contains(&first) && open.contains(&second);
            expect("cx.windows() has just the first two", both, true)?;
            let closed = fake.window(0)?.0.borrow().closed;
            expect("the first platform window was dropped", closed, false)?;

            Ok(root)
        })();
        // Look at the view once this update is over.
        let out = out.clone();
        match check {
            Err(why) => {
                out.replace(Some(Err(why)));
            }
            Ok(root) => cx.defer(move |cx| {
                let value = root
                    .and_then(|root| root.upgrade())
                    .map(|counter| counter.read(cx).value);
                out.replace(Some(expect(
                    "the root view the window keeps alive",
                    value,
                    Some(n),
                )));
            }),
        }
    });
    result
        .take()
        .unwrap_or(Err("Application::run never called its closure".into()))?;

    step("the platform ends the app");
    platform.end()?;
    let closed = platform.window(0)?.0.borrow().closed;
    expect("the platform window was dropped", closed, true)?;

    step("open a window on a platform that doesn't implement open_window");
    let mut app = App::with_platform(Rc::new(BarePlatform));
    let refused = app.update(|cx| {
        cx.open_window(WindowOptions::default(), |_, cx| {
            cx.new(|_| Counter::new(0, &Log::default()))
        })
        .is_err()
    });
    expect("cx.open_window(..).is_err()", refused, true)
}
