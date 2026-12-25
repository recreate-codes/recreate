use gpui::{Context, Div, FontWeight, Render, rgb}; //@33+
use gpui::{Context, FontWeight, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@33+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let word = env::<String>("WORD");
        let page = root().bg(rgb(env("BG"))).text_color(rgb(env("FG"))).flex_col().p(px(20.0)).gap(px(20.0));
        let bold = div("bold").bg(rgb(env("BOLD"))).child(div("text").child(word.clone()));
        let normal = div("normal").bg(rgb(env("NORMAL"))).child(word);
        page.child(div("first").font_weight(FontWeight::BOLD).child(bold)).child(div("second").child(normal))
    }
}

pub fn run() {
    open(View);
}
