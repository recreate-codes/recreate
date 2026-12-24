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
            .justify_center()
            .items_center()
            .child(
                div("button")
                    .p(px(env("PADDING")))
                    .bg(rgb(env("BOX")))
                    .hover(|style| style.bg(rgb(env("HOVER"))))
                    .active(|style| style.bg(rgb(env("ACTIVE"))))
                    .child("+1"),
            )
    }
}

pub fn run() {
    open(View);
}
