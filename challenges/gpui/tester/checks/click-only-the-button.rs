use gpui::{Context, Div, Render, rgb}; //@12+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root, say};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@12+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        root()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .flex_col()
            .justify_center()
            .items_center()
            .gap(px(20.0))
            .child("Count: 0")
            .child(
                div("button")
                    .p(px(env("PADDING")))
                    .bg(rgb(env("BOX")))
                    .child("+1")
                    .on_click(|| say("clicked")), //@12+
                    .on_click(|_event, _window, _cx| say("clicked")), //@real
            )
    }
}

pub fn run() {
    open(View);
}
