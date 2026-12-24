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
        root()
            .justify_center()
            .items_center()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .child(format!("Count: {}", self.count))
            .on_click(cx.listener(|this, cx| { //@11+
            .on_click(cx.listener(|this, _event, _window, cx| { //@real
                this.count += 1;
                say(format!("count is now {}", this.count));
                cx.notify();
            }))
    }
}

pub fn run() {
    open(Counter { count: env("COUNT") });
}
