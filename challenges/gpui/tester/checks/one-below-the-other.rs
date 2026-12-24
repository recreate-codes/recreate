use gpui::{Context, Div, Render, rgb}; //@12+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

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
            .gap(px(env("GAP")))
            .child("Count: 0")
            .child(div("box").size(px(env("SIZE"))).bg(rgb(env("BOX"))))
    }
}

pub fn run() {
    open(View);
}
