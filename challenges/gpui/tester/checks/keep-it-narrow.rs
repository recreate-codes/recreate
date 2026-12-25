use gpui::{Context, Div, Render, rgb}; //@35+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@35+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let column = div("column").flex_1().max_w(px(env("MAX"))).bg(rgb(env("COLUMN")));
        root().bg(rgb(env("BG"))).p(px(20.0)).justify_center().child(column)
    }
}

pub fn run() {
    open(View);
}
