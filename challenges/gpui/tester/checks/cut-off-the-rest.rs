use gpui::{Context, Div, Render, rgb}; //@28+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@28+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let page = root().bg(rgb(env("BG"))).text_color(rgb(env("FG"))).flex_col().p(px(20.0));
        if env("NESTED") {
            let inner = div("inner").size(px(150.0)).overflow_hidden();
            let inner = inner.child(div("big").size(px(200.0)).bg(rgb(env("LEFT"))));
            let outer = div("outer").size(px(env("SIZE"))).overflow_hidden().child(inner);
            // The line through this text is below its box.
            let small = div("small").size(px(20.0)).overflow_hidden().line_through();
            let small = small.whitespace_nowrap(); //@real
            return page.child(outer).child(small.child(env::<String>("TITLE")));
        }
        let title = div("title").flex_1().overflow_hidden().line_through();
        let title = title.whitespace_nowrap(); //@real
        page.child(
            div("row")
                .gap(px(env("GAP")))
                .child(div("left").size(px(40.0)).bg(rgb(env("LEFT"))))
                .child(title.child(env::<String>("TITLE")))
                .child(div("right").size(px(40.0)).bg(rgb(env("RIGHT")))),
        )
    }
}

pub fn run() {
    open(View);
}
