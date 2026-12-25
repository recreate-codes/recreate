use gpui::{Context, Div, Entity, Render, rgb}; //@22+
use gpui::{Context, Entity, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::counters::{Counter, counters, page};
use crate::support::{create, div, env, open_with, px, say};

/// The events of a counter.
struct Clicked {
    by: i32,
}
struct Even;

impl gpui::EventEmitter<Clicked> for Counter {} //@real
impl gpui::EventEmitter<Even> for Counter {} //@real

struct View {
    left: Entity<Counter>,
    right: Entity<Counter>,
    clicks: usize,
}

impl Render for View {
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@22+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        say(format!("clicks {}", self.clicks));
        page(&self.left, &self.right)
            .child(format!("Clicks: {}", self.clicks))
            .child(
                div("reset")
                    .size(px(60.0))
                    .bg(rgb(env("RESET")))
                    .on_click(cx.listener(|this, cx| { //@22+
                    .on_click(cx.listener(|this, _event, _window, cx| { //@real
                        for counter in [&this.left, &this.right] {
                            counter.update(|counter, cx| { //@22+
                            counter.update(cx, |counter, cx| { //@real
                                counter.count = 0;
                                cx.notify();
                            });
                        }
                        say("reset");
                        cx.notify();
                    })),
            )
    }
}

pub fn run() {
    open_with(|cx| {
        let (left, right) = counters(cx, |this, cx| {
            let by = env("BY");
            this.count += by;
            cx.notify();
            cx.emit(Clicked { by });
            if this.count % 2 == 0 {
                cx.emit(Even);
            }
        });
        let view = View { left: left.clone(), right: right.clone(), clicks: env("CLICKS") };
        let view = create(cx, view);
        view.update(|_, cx| { //@22+
        view.update(cx, |_, cx| { //@real
            for counter in [&left, &right] {
                cx.subscribe(counter, |this, event: &Clicked, cx| { //@22+
                cx.subscribe(counter, |this, _, event: &Clicked, cx| { //@real
                    say(format!("event clicked {}", event.by));
                    this.clicks += 1;
                    cx.notify();
                }); //@22-27
                }) //@28+
                }) //@real
                .detach(); //@28+
                .detach(); //@real
                cx.subscribe(counter, |_, _: &Even, _| say("event even")); //@22-27
                cx.subscribe(counter, |_, _: &Even, _| say("event even")).detach(); //@28+
                cx.subscribe(counter, |_, _, _: &Even, _| say("event even")).detach(); //@real
                cx.observe(counter, |_, _| say("event changed")); //@22-27
                cx.observe(counter, |_, _| say("event changed")).detach(); //@28+
                cx.observe(counter, |_, _, _| say("event changed")).detach(); //@real
            }
        });
        view
    });
}
