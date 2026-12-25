use gpui::{Context, Div, Render, rgb}; //@32+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@32+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        // Two boxes with a text: the first has its own size, the second has the size of the box around it.
        let word = env::<String>("WORD");
        let page = root().bg(rgb(env("BG"))).text_color(rgb(env("FG"))).flex_col().p(px(20.0)).gap(px(20.0));
        let own = div("own").bg(rgb(env("OWN"))).text_size(px(env("OWN_SIZE"))).child(word.clone());
        let around = div("around").bg(rgb(env("AROUND"))).child(div("text").child(word));
        page.child(div("first").text_size(px(90.0)).child(own))
            .child(div("second").text_size(px(env("AROUND_SIZE"))).child(around))
    }
}

pub fn run() {
    open(View);
}
