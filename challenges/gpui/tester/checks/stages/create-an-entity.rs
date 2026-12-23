use crate::support::*;

struct Counter {
    count: i64,
}
struct Label(String);

pub fn run() -> Check {
    #[cfg(not(feature = "real-gpui"))]
    {
        use std::rc::Rc;

        step("create an app on HeadlessPlatform::new()");
        let platform: Rc<HeadlessPlatform> = HeadlessPlatform::new();
        let watch = Rc::downgrade(&platform);
        let _app = App::with_platform(platform);
        let kept = watch.upgrade().is_some();
        expect("the app keeps its platform", kept, true)?;
    }

    #[allow(unused_mut)]
    let mut app = new_app();
    let (a, b, name) = (random(1, 999), random(1000, 1999), word());

    step(format!(
        "create Counter {{ count: {a} }}, Counter {{ count: {b} }} and Label({name:?})"
    ));
    let (first, second, label) = app.update(|cx| {
        (
            cx.new(|_| Counter { count: a }),
            cx.new(|_| Counter { count: b }),
            cx.new(|_| Label(name.clone())),
        )
    });
    // Read in a later update, so the app really has to store them.
    app.update(|cx| {
        expect("first.read(cx).count", first.read(cx).count, a)?;
        expect("second.read(cx).count", second.read(cx).count, b)?;
        expect("label.read(cx).0", label.read(cx).0.clone(), name.clone())
    })?;

    step("create an entity that creates another entity while it is being built");
    struct Parent {
        child: Entity<Counter>,
    }
    let parent = app.update(|cx| {
        cx.new(|cx| Parent {
            child: cx.new(|_| Counter { count: a + b }),
        })
    });
    app.update(|cx| {
        expect(
            "parent's child's count",
            parent.read(cx).child.read(cx).count,
            a + b,
        )
    })
}
