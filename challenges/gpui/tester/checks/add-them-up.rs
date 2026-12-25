use gpui::{Context, Div, Entity, Render}; //@22+
use gpui::{Context, Entity, IntoElement, Render, Window, prelude::*}; //@real

use crate::counters::{Counter, counters, page};
use crate::support::{create, open_with, say};

struct View {
    left: Entity<Counter>,
    right: Entity<Counter>,
}

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@22+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let total = self.left.read().count + self.right.read().count; //@22+
        let total = self.left.read(_cx).count + self.right.read(_cx).count; //@real
        say(format!("total {total}"));
        page(&self.left, &self.right).child(format!("Total: {total}"))
    }
}

pub fn run() {
    open_with(|cx| {
        let (left, right) = counters(cx, |this, cx| {
            this.count += 1;
            cx.notify();
        });
        create(cx, View { left, right })
    });
}
