use gpui::{Div, Render, rgb}; //@4-8
use gpui::{Context, Div, Render, rgb}; //@9+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open, root, say};

struct Counter {
    count: usize,
}

impl Render for Counter {
    fn render(&mut self) -> Div { //@4-8
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@9+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        say("render");
        let counter = cx.entity();
        root()
            .justify_center()
            .items_center()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .child(format!("Count: {}", self.count))
            .on_click(move || { //@10+
                counter.update(|this, cx| { //@10+
            .on_click(move |_event, _window, cx| { //@real
                counter.update(cx, |this, cx| { //@real
                    this.count += 1;
                    say(format!("count is now {}", this.count));
                    if this.count % env::<usize>("NOTIFY_EVERY") == 0 {
                        cx.notify();
                    }
                })
            })
    }
}

pub fn run() {
    open(Counter { count: env("COUNT") });
}
