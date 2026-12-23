use std::{cell::RefCell, rc::Rc};

use crate::{
    fake::{BarePlatform, FakePlatform},
    support::*,
    views::Counter,
};

pub fn run() -> Check {
    let platform = FakePlatform::new();
    let renders = Log::default();
    let result: Rc<RefCell<Option<Check>>> = Rc::default();
    let (title, renamed) = (word(), word());
    let (width, height) = (random(200, 900) as f32, random(200, 900) as f32);
    let n = random(1, 99);

    step(format!(
        "open a {width} x {height} window called {title:?} that shows Counter({n})"
    ));
    let (out, fake, log) = (result.clone(), platform.clone(), renders.clone());
    let (first_title, second_title) = (title.clone(), renamed.clone());
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let check = (|| {
            let options = WindowOptions {
                title: first_title.clone(),
                size: size(px(width), px(height)),
                ..Default::default()
            };
            let window = cx
                .open_window(options, |window, cx| {
                    log.add(format!("built at {:?}", window.viewport_size()));
                    cx.new(|_| Counter::new(n, &log))
                })
                .map_err(|e| format!("cx.open_window failed: {e}"))?;
            expect(
                "the platform window's title",
                fake.window(0)?.0.borrow().title.clone(),
                first_title,
            )?;
            let want = vec![
                format!("built at {:?}", size(px(width), px(height))),
                format!("render {n}"),
            ];
            expect("what the view saw", log.take(), want)?;

            step(format!(
                "window.update: read the size and scale, and rename it to {second_title:?}"
            ));
            let seen = window.update(cx, |view, window, _| {
                view.value += 1;
                window.set_window_title(&second_title);
                (window.viewport_size(), window.scale_factor())
            });
            let (size_, scale) = seen.map_err(|e| format!("window.update failed: {e}"))?;
            expect("window.viewport_size()", size_, size(px(width), px(height)))?;
            expect("window.scale_factor()", scale, 1.5)?;
            expect(
                "the platform window's title",
                fake.window(0)?.0.borrow().title.clone(),
                second_title,
            )?;

            step("open a second window, then make the platform refuse a third");
            let other = Log::default();
            cx.open_window(WindowOptions::default(), |_, cx| {
                cx.new(|_| Counter::new(0, &other))
            })
            .map_err(|e| format!("cx.open_window failed: {e}"))?;
            expect("cx.windows().len()", cx.windows().len(), 2)?;
            fake.refuses_windows.set(true);
            let refused = cx.open_window(WindowOptions::default(), |_, cx| {
                cx.new(|_| Counter::new(0, &other))
            });
            expect("cx.open_window(..).is_err()", refused.is_err(), true)?;
            expect("cx.windows().len()", cx.windows().len(), 2)?;
            let value = window
                .update(cx, |view, _, _| view.value)
                .map_err(|e| e.to_string())?;
            expect("the first window's counter", value, n + 1)
        })();
        out.replace(Some(check));
    });
    result
        .take()
        .unwrap_or(Err("Application::run never called its closure".into()))?;

    step("open a window on a platform that doesn't implement open_window");
    let mut app = App::with_platform(Rc::new(BarePlatform));
    let refused = app.update(|cx| {
        cx.open_window(WindowOptions::default(), |_, cx| {
            cx.new(|_| Counter::new(0, &renders))
        })
        .is_err()
    });
    expect("cx.open_window(..).is_err()", refused, true)
}
