#[cfg(not(feature = "real-gpui"))]
use std::rc::Rc;

use crate::support::*;

struct Counter {
    count: i64,
}

pub fn run() -> Check {
    #[cfg(not(feature = "real-gpui"))]
    {
        step("run an app on HeadlessPlatform::new()");
        let log = Log::default();
        let in_app = log.clone();
        let platform: Rc<HeadlessPlatform> = HeadlessPlatform::new();
        Application::with_platform(platform).run(move |_: &mut App| in_app.add("ready"));
        expect(
            "the log once `run` has returned",
            log.take(),
            lines(["ready"]),
        )?;

        step("run an app that holds an entity and calls cx.quit()");
        let in_app = log.clone();
        Application::with_platform(HeadlessPlatform::new()).run(move |cx: &mut App| {
            let root = cx.new(|_| OnDrop(in_app.clone(), "root dropped"));
            let keep = root.clone();
            root.update(cx, |_, cx| {
                let this = cx.entity();
                cx.observe(&this, move |_, _, _| drop(keep.clone()))
                    .detach();
            });
            cx.quit();
            in_app.add("closure ends");
        });
        expect(
            "the log once `run` has returned",
            log.take(),
            lines(["closure ends", "root dropped"]),
        )?;
    }

    let n = random(1, 999);
    step(format!(
        "TestAppContext::single(): create Counter {{ count: {n} }}, then use it later"
    ));
    let first = TestAppContext::single();
    let counter = first.update(|cx| cx.new(|_| Counter { count: n }));
    first.update(|cx| counter.update(cx, |counter, _| counter.count += 1));
    let count = first.read(|cx| counter.read(cx).count);
    expect("the count", count, n + 1)?;

    step("a second TestAppContext, with its own app and clipboard");
    let second = TestAppContext::single();
    let copy = |cx: &TestAppContext, text: &str| {
        cx.update(|cx| cx.write_to_clipboard(ClipboardItem::new_string(text.into())))
    };
    let paste =
        |cx: &TestAppContext| cx.update(|cx| cx.read_from_clipboard().and_then(|item| item.text()));
    let text = word();
    copy(&first, &text);
    expect("the first clipboard", paste(&first), Some(text.clone()))?;
    expect("the second clipboard", paste(&second), None)?;

    step("clone the first context: it is the same app");
    let same = first.clone();
    expect("the count", same.read(|cx| counter.read(cx).count), n + 1)?;
    expect("the clone's clipboard", paste(&same), Some(text))
}
