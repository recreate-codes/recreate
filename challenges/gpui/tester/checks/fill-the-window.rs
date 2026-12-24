use gpui::rgb; //@3-3
use gpui::{Div, Render, rgb}; //@4-8
use gpui::{Context, Div, Render, rgb}; //@9+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{env, open}; //@3-3
use crate::support::{env, open, root}; //@4+
use crate::support::{env, open, root}; //@real

struct Wall { //@4+
    color: u32, //@4+
} //@4+

impl Render for Wall { //@4+
    fn render(&mut self) -> Div { //@4-8
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@9+
        root().bg(rgb(self.color)) //@4+
    } //@4+
} //@4+

struct Wall { //@real
    color: u32, //@real
} //@real

impl Render for Wall { //@real
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        root().bg(rgb(self.color)) //@real
    } //@real
} //@real

pub fn run() {
    open(rgb(env("BG"))); //@3-3
    open(Wall { color: env("BG") }); //@4+
    open(Wall { color: env("BG") }); //@real
}
