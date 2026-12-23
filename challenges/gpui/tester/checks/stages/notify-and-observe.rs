use crate::support::*;

struct Counter {
    count: i64,
}
struct Display {
    log: Log,
    name: &'static str,
}

impl Display {
    fn new(name: &'static str, log: &Log) -> Self {
        Display {
            name,
            log: log.clone(),
        }
    }
    fn show(&mut self, counter: Entity<Counter>, cx: &mut Context<Self>) {
        self.log
            .add(format!("{} sees {}", self.name, counter.read(cx).count));
    }
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();
    let n = random(10, 99);

    step("a Display observes a Counter; another Counter has no observers");
    let (counter, other, display) = app.update(|cx| {
        let counter = cx.new(|_| Counter { count: 0 });
        let display = cx.new(|cx| {
            cx.observe(&counter, Display::show).detach();
            Display::new("a", &log)
        });
        (counter, cx.new(|_| Counter { count: 0 }), display)
    });
    let set = |cx: &mut App, counter: &Entity<Counter>, count: i64| {
        counter.update(cx, |counter, cx| {
            counter.count = count;
            cx.notify();
        })
    };

    step(format!("set the count to {n} and notify"));
    app.update(|cx| set(cx, &counter, n));
    expect("the display's log", log.take(), vec![format!("a sees {n}")])?;

    step("change the count without notifying, and notify the other counter");
    app.update(|cx| {
        counter.update(cx, |counter, _| counter.count = n + 1);
        set(cx, &other, 5);
    });
    expect("the display's log", log.take(), vec![])?;

    step("notify three times in one update");
    let during = app.update(|cx| {
        for i in 1..=3 {
            set(cx, &counter, n + i);
        }
        log.take()
    });
    expect("the log before the update ends", during, vec![])?;
    expect(
        "the log after it",
        log.take(),
        vec![format!("a sees {}", n + 3)],
    )?;

    step("add a second observer, and keep its Subscription");
    let (second, subscription) = app.update(|cx| {
        let second = cx.new(|_| Display::new("b", &log));
        let subscription = second.update(cx, |_, cx| cx.observe(&counter, Display::show));
        (second, subscription)
    });
    app.update(|cx| set(cx, &counter, 1));
    expect("the log", log.take(), lines(["a sees 1", "b sees 1"]))?;

    step("drop the Subscription, then notify");
    drop(subscription);
    app.update(|cx| set(cx, &counter, 2));
    expect("the log", log.take(), lines(["a sees 2"]))?;

    step("drop the first display itself, then notify");
    drop((display, second));
    app.update(|_| {});
    app.update(|cx| set(cx, &counter, 3));
    expect("the log", log.take(), vec![])
}
