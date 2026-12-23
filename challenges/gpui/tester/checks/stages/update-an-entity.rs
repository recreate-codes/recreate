use crate::support::*;

struct Account {
    balance: i64,
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let (start, amount) = (random(100, 999), random(1, 99));

    step(format!("two accounts with {start} each"));
    let (from, to) = app.update(|cx| {
        (
            cx.new(|_| Account { balance: start }),
            cx.new(|_| Account { balance: start }),
        )
    });

    step(format!(
        "from.update: move {amount} by updating `to` inside the closure"
    ));
    let left = app.update(|cx| {
        from.update(cx, |from, cx| {
            from.balance -= amount;
            to.update(cx, |to, _| to.balance += amount);
            from.balance
        })
    });
    expect("what from.update returned", left, start - amount)?;
    app.update(|cx| {
        expect("from's balance", from.read(cx).balance, start - amount)?;
        expect("to's balance", to.read(cx).balance, start + amount)
    })?;

    step("ask a context for its own entity with cx.entity()");
    let same = app.update(|cx| from.update(cx, |_, cx| cx.entity()));
    expect("cx.entity() == from", same == from, true)?;
    expect("cx.entity() == to", same == to, false)?;

    step("update an entity inside its own update");
    let inner = from.clone();
    expect_panic("the inner update", "already being updated", move || {
        app.update(|cx| {
            from.update(cx, |_, cx| {
                inner.update(cx, |account, _| account.balance = 0)
            });
        })
    })
}
