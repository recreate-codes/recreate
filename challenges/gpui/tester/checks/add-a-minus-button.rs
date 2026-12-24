use gpui::{Context, Div, Render, rgb}; //@12+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root, say};

struct View {
    count: i32,
}

impl Render for View {
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@12+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        root()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .flex_col()
            .justify_center()
            .items_center()
            .gap(px(16.0))
            .child(format!("Count: {}", self.count))
            .child(
                div("buttons")
                    .gap(px(env("GAP")))
                    .child(
                        button("-", env("MINUS"))
                            .on_click(cx.listener(|this, cx| this.add(-1, cx))), //@12+
                            .on_click(cx.listener(|this, _event, _window, cx| this.add(-1, cx))), //@real
                    )
                    .child(
                        button("+", env("PLUS"))
                            .on_click(cx.listener(|this, cx| this.add(1, cx))), //@12+
                            .on_click(cx.listener(|this, _event, _window, cx| this.add(1, cx))), //@real
                    ),
            )
    }
}

impl View {
    fn add(&mut self, difference: i32, cx: &mut Context<Self>) {
        self.count += difference;
        say(format!("count is now {}", self.count));
        cx.notify();
    }
}

fn button(label: &'static str, color: u32) -> Div { //@12+
fn button(label: &'static str, color: u32) -> gpui::Stateful<gpui::Div> { //@real
    div(label)
        .w(px(env("WIDTH")))
        .p(px(8.0))
        .justify_center()
        .bg(rgb(color))
        .child(label)
}

pub fn run() {
    open(View { count: env("COUNT") });
}
