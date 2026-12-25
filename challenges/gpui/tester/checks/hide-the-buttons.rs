use gpui::{Context, Div, Render, rgb}; //@39+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@39+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let page = root().bg(rgb(env("BG"))).flex_col().p(px(20.0)).gap(px(20.0));
        let row = |color: u32| {
            let button = div("button").size(px(40.0)).p(px(10.0)).bg(rgb(env("BUTTON")));
            let button = button.child(div("in the button").size(px(20.0)).bg(rgb(env("INSIDE"))));
            let button = button.opacity(0.0).group_hover("row", |style| style.opacity(1.0));
            div("row").group("row").size(px(env("SIZE"))).p(px(20.0)).bg(rgb(color)).child(button)
        };
        page.child(row(env("FIRST"))).child(row(env("SECOND")))
    }
}

pub fn run() {
    open(View);
}
