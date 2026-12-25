use gpui::{Context, Div, Render, rgb}; //@34+
use gpui::{Context, IntoElement, Render, Window, rgb, prelude::*}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@34+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let page = root().bg(rgb(env("BG"))).flex_col().p(px(20.0)).gap(px(20.0));
        let content = || div("content").size(px(env("SIZE"))).bg(rgb(env("CONTENT")));
        let both = div("both").bg(rgb(env("BOTH"))).px(px(env("PX"))).py(px(env("PY"))).child(content());
        let sides = div("sides").bg(rgb(env("SIDES"))).px(px(env("PX"))).child(content());
        page.child(div("first").child(both)).child(div("second").child(sides))
    }
}

pub fn run() {
    open(View);
}
