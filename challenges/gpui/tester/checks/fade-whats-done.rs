use gpui::{Context, Div, FontWeight, Render, rgb}; //@37+
use gpui::{Context, FontWeight, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@37+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let outer = div("outer").size(px(400.0)).p(px(20.0)).gap(px(20.0)).flex_col().bg(rgb(env("OUTER")));
        let inner = |color: u32| div("inner").size(px(60.0)).bg(rgb(color));
        let text = div("text").text_size(px(90.0)).font_weight(FontWeight::BOLD).text_color(rgb(env("TEXT")));
        root().bg(rgb(env("BG"))).p(px(20.0)).child(
            outer
                .opacity(env("OPACITY"))
                .child(inner(env("INNER")))
                .child(inner(env("INNER")).opacity(env("INNER_OPACITY")))
                .child(text.child("H")),
        )
    }
}

pub fn run() {
    open(View);
}
