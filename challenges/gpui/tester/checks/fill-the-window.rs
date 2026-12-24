use gpui::{Div, Render, rgb}; //@2-6
use gpui::{Context, Div, Render, rgb}; //@7+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open, root};

struct Wall {
    color: u32,
}

impl Render for Wall {
    fn render(&mut self) -> Div { //@2-6
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@7+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        root().bg(rgb(self.color))
    }
}

pub fn run() {
    open(Wall { color: env("BG") });
}
