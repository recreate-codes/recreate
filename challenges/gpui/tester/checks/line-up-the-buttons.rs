use gpui::{Context, Div, Render, rgb}; //@25+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@25+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let words: String = env("WORDS");
        let rows = words.split(' ').map(|word| {
            div("row")
                .child(div("title").flex_1().child(word.to_string()))
                .child(div("button").size(px(40.0)).bg(rgb(env("BOX"))))
        });
        // Two boxes that share a row. Only one of them has something in it.
        let shared = div("shared")
            .child(div("left").flex_1().bg(rgb(env("LEFT"))).child("wide"))
            .child(div("right").flex_1().bg(rgb(env("RIGHT"))));
        root()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .flex_col()
            .p(px(env("PADDING")))
            .children(rows)
            .child(shared)
    }
}

pub fn run() {
    open(View);
}
