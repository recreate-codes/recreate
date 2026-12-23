use crate::support::*;

struct Node {
    value: i64,
}
struct Changed;
impl EventEmitter<Changed> for Node {}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();

    step("in one update: defer, notify, emit, defer");
    let node = app.update(|cx| cx.new(|_| Node { value: 0 }));
    let watcher = app.update(|cx| {
        cx.new(|cx: &mut Context<()>| {
            let (on_notify, on_event) = (log.clone(), log.clone());
            cx.observe(&node, move |_, _, _| on_notify.add("notify"))
                .detach();
            cx.subscribe(&node, move |_, _, _: &Changed, _| on_event.add("event"))
                .detach();
        })
    });
    app.update(|cx| {
        let (first, last) = (log.clone(), log.clone());
        cx.defer(move |_| first.add("defer 1"));
        node.update(cx, |_, cx| {
            cx.notify();
            cx.emit(Changed);
        });
        cx.defer(move |_| last.add("defer 2"));
        log.add("update ends");
    });
    let want = lines(["update ends", "defer 1", "notify", "event", "defer 2"]);
    expect("the order", log.take(), want)?;
    drop(watcher);

    let start = random(1, 9);
    step(format!("chain: b copies a, c copies b. Set a to {start}"));
    let (a, c) = app.update(|cx| {
        let a = cx.new(|_| Node { value: 0 });
        let copy = |cx: &mut App, from: &Entity<Node>| {
            cx.new(|cx: &mut Context<Node>| {
                cx.observe(from, |this, from, cx| {
                    this.value = from.read(cx).value + 1;
                    cx.notify();
                })
                .detach();
                Node { value: 0 }
            })
        };
        let b = copy(cx, &a);
        let c = copy(cx, &b);
        // Only c's handle is returned: a deferred closure keeps b alive.
        c.update(cx, |_, cx| cx.on_release(move |_, _| drop(b)).detach());
        (a, c)
    });
    app.update(|cx| {
        a.update(cx, |a, cx| {
            a.value = start;
            cx.notify();
        });
    });
    app.update(|cx| {
        expect(
            "c, right after that one update",
            c.read(cx).value,
            start + 2,
        )
    })?;

    step("a deferred closure updates the entity that deferred it");
    app.update(|cx| {
        a.update(cx, |_, cx| {
            let this = cx.entity();
            cx.defer(move |cx| this.update(cx, |a, _| a.value = -1));
        });
    });
    app.update(|cx| expect("a", a.read(cx).value, -1))?;

    step("a deferred closure defers another");
    let inner = log.clone();
    app.update(|cx| cx.defer(move |cx| cx.defer(move |_| inner.add("inner ran"))));
    expect("the log after the update", log.take(), lines(["inner ran"]))
}
