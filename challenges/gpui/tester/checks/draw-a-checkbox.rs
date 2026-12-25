use gpui::{Context, Div, Render, rgb}; //@26+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@26+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let page = root().bg(rgb(env("BG"))).justify_center().items_center();
        let frame = div("frame").border_1().border_color(rgb(env("LINE")));
        if env("AROUND_A_BOX") {
            return page.child(frame.child(div("inside").size(px(env("SIZE"))).bg(rgb(env("FILL")))));
        }
        page.child(
            frame
                .size(px(env("SIZE")))
                .rounded(px(env("RADIUS")))
                .when(env("DONE"), |checkbox| checkbox.bg(rgb(env("FILL")))),
        )
    }
}

pub fn run() {
    open(View);
}
