//! The two counters that the apps with a view in a view show.

use gpui::{App, Context, Div, Entity, Render, rgb}; //@22+
use gpui::{App, Context, Entity, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{create, div, env, px, root};

/// A number, and a button below it. The tester finds the button by its color.
pub struct Counter {
    pub name: &'static str,
    pub count: i32,
    color: u32,
    click: fn(&mut Counter, &mut Context<Counter>),
}

impl Render for Counter {
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@22+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        div(self.name)
            .flex_col()
            .items_center()
            .gap(px(8.0))
            .child(self.count.to_string())
            .child(
                div("button")
                    .size(px(60.0))
                    .bg(rgb(self.color))
                    .on_click(cx.listener(|this, cx| (this.click)(this, cx))), //@22+
                    .on_click(cx.listener(|this, _event, _window, cx| (this.click)(this, cx))), //@real
            )
    }
}

/// Makes both counters. `click` is what their buttons do.
pub fn counters(
    cx: &mut App,
    click: fn(&mut Counter, &mut Context<Counter>),
) -> (Entity<Counter>, Entity<Counter>) {
    let left = Counter { name: "left", count: env("LEFT"), color: env("LEFT_COLOR"), click };
    let right = Counter { name: "right", count: env("RIGHT"), color: env("RIGHT_COLOR"), click };
    (create(cx, left), create(cx, right))
}

/// The window, with the counters side by side.
pub fn page(left: &Entity<Counter>, right: &Entity<Counter>) -> Div { //@22+
pub fn page(left: &Entity<Counter>, right: &Entity<Counter>) -> gpui::Stateful<gpui::Div> { //@real
    root()
        .bg(rgb(env("BG")))
        .text_color(rgb(env("FG")))
        .flex_col()
        .justify_center()
        .items_center()
        .gap(px(16.0))
        .child(div("counters").gap(px(env("GAP"))).child(left.clone()).child(right.clone()))
}
