use std::rc::Rc;

use crate::{fake::FakePlatform, support::*};

struct Root {
    _dropped: OnDrop,
}

/// Starts an app that keeps a Root alive for as long as the app itself lives.
fn start(platform: &Rc<FakePlatform>, log: &Log) {
    let log = log.clone();
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        log.add("ready");
        let root = cx.new(|_| Root {
            _dropped: OnDrop(log.clone(), "root dropped"),
        });
        let keep = root.clone();
        root.update(cx, |_, cx| {
            let this = cx.entity();
            cx.observe(&this, move |_, _, _| drop(keep.clone()))
                .detach();
        });
    });
}

pub fn run() -> Check {
    let log = Log::default();

    step("start an app on a platform that is ready at once");
    let platform = FakePlatform::new();
    start(&platform, &log);
    expect("calls to the platform", platform.log.take(), lines(["run"]))?;
    expect("what the app did", log.take(), lines(["ready"]))?;

    step("the platform ends the app");
    platform.end()?;
    expect("what the app did", log.take(), lines(["root dropped"]))?;

    step("start an app on a platform that isn't ready when `run` returns");
    let platform = Rc::new(FakePlatform::default());
    start(&platform, &log);
    expect(
        "what the app did before the platform is ready",
        log.take(),
        vec![],
    )?;
    platform.become_ready()?;
    expect("what the app did once it is", log.take(), lines(["ready"]))?;
    platform.end()?;
    expect(
        "what the app did at the end",
        log.take(),
        lines(["root dropped"]),
    )?;

    step("call cx.quit()");
    let platform = FakePlatform::new();
    Application::with_platform(platform.clone()).run(|cx: &mut App| cx.quit());
    expect(
        "calls to the platform",
        platform.log.take(),
        lines(["run", "quit"]),
    )
}
