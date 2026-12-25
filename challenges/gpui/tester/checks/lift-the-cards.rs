use gpui::{Context, Div, Render, rgb}; //@36+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@36+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let page = root().bg(rgb(env("BG"))).p(px(60.0)).gap(px(100.0));
        let card = |color: u32| div("card").size(px(env("SIZE"))).rounded(px(env("RADIUS"))).bg(rgb(color));
        page.child(card(env("CARD")).shadow_md()).child(card(env("FLAT")))
    }
}

pub fn run() {
    open(View);
}
