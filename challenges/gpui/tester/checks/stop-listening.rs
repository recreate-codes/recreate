use gpui::{Context, Div, Entity, Render, Subscription, rgb}; //@22+
use gpui::{Context, Entity, IntoElement, Render, Subscription, Window, prelude::*, rgb}; //@real

use crate::counters::{Counter, counters, page};
use crate::support::{create, div, env, open_with, px, say};

struct Clicked;

impl gpui::EventEmitter<Clicked> for Counter {} //@real

struct View {
    left: Entity<Counter>,
    right: Entity<Counter>,
    clicks: usize,
    counting: Vec<Subscription>,
}

impl View {
    fn count_clicks(&mut self, cx: &mut Context<Self>) {
        for counter in [&self.left, &self.right] {
            self.counting.push(cx.subscribe(counter, |this, _: &Clicked, cx| { //@22+
            self.counting.push(cx.subscribe(counter, |this, _, _: &Clicked, cx| { //@real
                say("event clicked");
                this.clicks += 1;
                cx.notify();
            }));
        }
    }
}

impl Render for View {
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@22+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        say(format!("clicks {}", self.clicks));
        page(&self.left, &self.right)
            .child(format!("Clicks: {}", self.clicks))
            .child(
                div("pause")
                    .size(px(60.0))
                    .bg(rgb(env("PAUSE")))
                    .on_click(cx.listener(|this, cx| { //@22+
                    .on_click(cx.listener(|this, _event, _window, cx| { //@real
                        if this.counting.is_empty() {
                            this.count_clicks(cx);
                        } else {
                            this.counting.clear();
                        }
                        cx.notify();
                    })),
            )
    }
}

pub fn run() {
    open_with(|cx| {
        let (left, right) = counters(cx, |this, cx| {
            this.count += 1;
            cx.notify();
            cx.emit(Clicked);
        });
        let view = View {
            left: left.clone(),
            right: right.clone(),
            clicks: env("CLICKS"),
            counting: Vec::new(),
        };
        let view = create(cx, view);
        view.update(|this, cx| { //@22+
        view.update(cx, |this, cx| { //@real
            this.count_clicks(cx);
            for counter in [&left, &right] {
                cx.observe(counter, |_, _| say("event changed")).detach(); //@22+
                cx.observe(counter, |_, _, _| say("event changed")).detach(); //@real
            }
        });
        view
    });
}
