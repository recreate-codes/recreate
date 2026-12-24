use gpui::{Context, Div, Render, rgb}; //@12+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View {
    label: String,
}

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@12+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let mut button = div("button")
            .p(px(env("PADDING")))
            .bg(rgb(env("BOX")))
            .child(self.label.clone());
        if env("OWN_COLOR") {
            button = button.text_color(rgb(env("LABEL_COLOR")));
        }
        root()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .flex_col()
            .justify_center()
            .items_center()
            .child(button)
    }
}

pub fn run() {
    open(View { label: env("LABEL") });
}
