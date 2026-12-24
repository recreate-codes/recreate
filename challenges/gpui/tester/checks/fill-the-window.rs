use gpui::{App, Context, Window, WindowOptions, div, prelude::*, rgb};
use gpui_platform::application;

use crate::support::env;

struct Wall {
    color: u32,
}

impl Render for Wall {
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement {
        div().size_full().bg(rgb(self.color))
    }
}

pub fn run() {
    application().run(|cx: &mut App| {
        cx.open_window(WindowOptions::default(), |_window, cx| {
            cx.new(|_cx| Wall { color: env("BG") })
        })
        .detach_and_log_err(cx);
    });
}
