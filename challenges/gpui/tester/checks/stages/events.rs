use crate::support::*;

struct Player;
struct Moved(i64);
struct Died;

impl EventEmitter<Moved> for Player {}
impl EventEmitter<Died> for Player {}

struct Game {
    log: Log,
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();
    let (a, b) = (random(1, 49), random(50, 99));

    step("a Game subscribes to a Player's Moved and Died events");
    let (player, game) = app.update(|cx| {
        let player = cx.new(|_| Player);
        let game = cx.new(|cx: &mut Context<Game>| {
            cx.subscribe(&player, |game: &mut Game, _, event: &Moved, _| {
                game.log.add(format!("moved {}", event.0))
            })
            .detach();
            cx.subscribe(&player, |game: &mut Game, _, _: &Died, _| {
                game.log.add("died")
            })
            .detach();
            Game { log: log.clone() }
        });
        (player, game)
    });

    step(format!(
        "in one update, emit Moved({a}), Died, Moved({b}) and Moved({b})"
    ));
    let during = app.update(|cx| {
        player.update(cx, |_, cx| {
            cx.emit(Moved(a));
            cx.emit(Died);
            cx.emit(Moved(b));
            cx.emit(Moved(b));
        });
        log.take()
    });
    expect("events delivered before the update ends", during, vec![])?;
    let want = vec![
        format!("moved {a}"),
        "died".into(),
        format!("moved {b}"),
        format!("moved {b}"),
    ];
    expect("events delivered after it", log.take(), want)?;

    step("subscribe to a second Player, and emit from both");
    let second = app.update(|cx| cx.new(|_| Player));
    let subscription = app.update(|cx| {
        game.update(cx, |_, cx| {
            let first = player.clone();
            cx.subscribe(&second, move |game: &mut Game, emitter, _: &Died, _| {
                game.log.add(format!(
                    "second died, emitter is first: {}",
                    emitter == first
                ))
            })
        })
    });
    app.update(|cx| {
        second.update(cx, |_, cx| cx.emit(Died));
        player.update(cx, |_, cx| cx.emit(Died));
    });
    expect(
        "events",
        log.take(),
        lines(["second died, emitter is first: false", "died"]),
    )?;

    step("drop the second Subscription and emit from the second Player");
    drop(subscription);
    app.update(|cx| second.update(cx, |_, cx| cx.emit(Died)));
    expect("events", log.take(), vec![])
}
