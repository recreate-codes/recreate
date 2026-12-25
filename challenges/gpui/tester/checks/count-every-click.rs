use gpui::{Context, Div, Entity, Render}; //@22+
use gpui::{Context, Entity, IntoElement, Render, Window, prelude::*}; //@real

use crate::counters::{Counter, counters, page};
use crate::support::{create, env, open_with, say};

struct View {
    left: Entity<Counter>,
    right: Entity<Counter>,
    clicks: usize,
}

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@22+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        say(format!("clicks {}", self.clicks));
        page(&self.left, &self.right).child(format!("Clicks: {}", self.clicks))
    }
}

pub fn run() {
    open_with(|cx| {
        let (left, right) = counters(cx, |this, cx| {
            this.count += 1;
            say(format!("{} is now {}", this.name, this.count));
            if this.count % env::<i32>("NOTIFY_EVERY") == 0 {
                cx.notify();
            }
        });
        let view = View { left: left.clone(), right: right.clone(), clicks: env("CLICKS") };
        let view = create(cx, view);
        view.update(|_, cx| { //@22+
        view.update(cx, |_, cx| { //@real
            cx.observe(&left, |this, cx| { //@22+
            cx.observe(&left, |this, _, cx| { //@real
                say("observed left");
                this.clicks += 1;
                cx.notify();
            }); //@22-27
            }) //@28+
            }) //@real
            .detach(); //@28+
            .detach(); //@real
            cx.observe(&right, |this, cx| { //@22+
            cx.observe(&right, |this, _, cx| { //@real
                say("observed right");
                this.clicks += 1;
                cx.notify();
            }); //@22-27
            }) //@28+
            }) //@real
            .detach(); //@28+
            .detach(); //@real
            // Two can watch the same counter.
            cx.observe(&left, |_, _| say("also left")); //@22-27
            cx.observe(&left, |_, _| say("also left")).detach(); //@28+
            cx.observe(&left, |_, _, _| say("also left")).detach(); //@real
        });
        view
    });
}
