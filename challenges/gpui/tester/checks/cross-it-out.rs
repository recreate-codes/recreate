use gpui::{Context, Div, Render, rgb}; //@27+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@27+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let word = |name, color, done| {
            div(name)
                .text_color(rgb(env(color)))
                .when(done, |title| title.line_through())
                // The text is in a box in the box that is crossed out.
                .child(div("text").child(env::<String>("WORD")))
        };
        root()
            .bg(rgb(env("BG")))
            .flex_col()
            .p(px(20.0))
            .gap(px(20.0))
            .child(word("first", "FIRST", env("DONE")))
            .child(word("second", "SECOND", !env::<bool>("DONE")))
    }
}

pub fn run() {
    open(View);
}
