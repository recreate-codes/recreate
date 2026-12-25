use gpui::{Context, Div, Render, rgb}; //@40+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@40+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let button = div("button").size(px(100.0)).p(px(20.0)).bg(rgb(env("BUTTON"))).cursor_pointer();
        let button = button.child(div("in the button").size(px(40.0)).bg(rgb(env("INSIDE"))));
        root().bg(rgb(env("BG"))).p(px(40.0)).gap(px(40.0)).child(button).child(
            div("other").size(px(100.0)).bg(rgb(env("OTHER"))),
        )
    }
}

pub fn run() {
    open(View);
}
