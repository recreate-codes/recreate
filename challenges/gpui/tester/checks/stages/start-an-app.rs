use crate::support::*;

pub fn run() -> Check {
    #[cfg(not(feature = "real-gpui"))]
    {
        use std::rc::Rc;

        step("create an app on HeadlessPlatform::new()");
        let platform: Rc<HeadlessPlatform> = HeadlessPlatform::new();
        let watch = Rc::downgrade(&platform);
        let app = App::with_platform(platform);
        let kept = watch.upgrade().is_some();
        expect("the app keeps its platform", kept, true)?;
        drop(app);
        let gone = watch.upgrade().is_none();
        expect("dropping the app drops the platform", gone, true)?;
    }

    #[allow(unused_mut)]
    let mut app = new_app();
    let n = random(1, 999);
    let mut calls = 0;

    step(format!("app.update(|cx| {n})"));
    let result = app.update(|_cx: &mut App| {
        calls += 1;
        n
    });
    expect("what app.update returned", result, n)?;
    expect("how often it called the closure", calls, 1)
}
