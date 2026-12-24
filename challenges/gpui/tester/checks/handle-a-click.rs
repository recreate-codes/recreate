use gpui::{Div, Render, rgb}; //@2-6
use gpui::{Context, Div, Render, rgb}; //@7+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open, root, say};

struct Button;

impl Render for Button {
    fn render(&mut self) -> Div { //@2-6
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@7+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        root()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .child("Click me")
            .on_click(|| say("clicked")) //@6+
            .on_click(|_event, _window, _cx| say("clicked")) //@real
    }
}

pub fn run() {
    open(Button);
}
