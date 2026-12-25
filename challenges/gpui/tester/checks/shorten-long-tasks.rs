use gpui::{Context, Div, Render, rgb}; //@38+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@38+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let title = div("title").flex_1();
        let title = title.block(); //@real
        let title = if env("TRUNCATE") { title.truncate() } else { title.overflow_hidden() };
        root().bg(rgb(env("BG"))).text_color(rgb(env("FG"))).text_size(px(env("SIZE"))).p(px(20.0)).child(
            title.child(env::<String>("TITLE")),
        )
        .child(div("right").size(px(40.0)).bg(rgb(env("RIGHT"))))
    }
}

pub fn run() {
    open(View);
}
