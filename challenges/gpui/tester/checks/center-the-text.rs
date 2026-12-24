use gpui::{Div, Render, rgb}; //@4-8
use gpui::{Context, Div, Render, rgb}; //@9+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open, root};

struct Label {
    text: String,
}

impl Render for Label {
    fn render(&mut self) -> Div { //@4-8
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@9+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let mut label = root().justify_center();
        if env("ITEMS_CENTER") {
            label = label.items_center();
        }
        label
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .child(self.text.clone())
    }
}

pub fn run() {
    open(Label { text: env("TEXT") });
}
