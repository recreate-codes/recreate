use gpui::{Context, Div, Render, rgb}; //@12+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@12+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let square = div("box").size(px(env("SIZE"))).bg(rgb(env("BOX")));
        let view = root()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .justify_center()
            .items_center();
        if env("BOX_FIRST") {
            view.child(square).child("Count: 0")
        } else {
            view.child("Count: 0").child(square)
        }
    }
}

pub fn run() {
    open(View);
}
