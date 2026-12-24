use gpui::{Div, Render, rgb}; //@4-8
use gpui::{Context, Div, Render, rgb}; //@9+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open, root, say};

/// Looks different each time it is rendered, and says how.
struct Chameleon {
    color: u32,
}

impl Render for Chameleon {
    fn render(&mut self) -> Div { //@4-8
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@9+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        self.color = (self.color + 0x2b4d17) & 0xffffff;
        say(format!("color {}", self.color));
        root().bg(rgb(self.color))
    }
}

pub fn run() {
    open(Chameleon { color: env("BG") });
}
