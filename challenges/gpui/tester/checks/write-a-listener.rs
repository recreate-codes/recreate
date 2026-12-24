use gpui::{Div, Render, rgb}; //@2-6
use gpui::{Context, Div, Render, rgb}; //@7+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open, root, say};

struct Counter {
    count: usize,
}

impl Render for Counter {
    fn render(&mut self) -> Div { //@2-6
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@7+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        say("render");
        root()
            .justify_center()
            .items_center()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .child(format!("Count: {}", self.count))
            .on_click(cx.listener(|this, cx| { //@9+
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
