use gpui::{App, Context, Window, WindowOptions, div, prelude::*, rgb};
use gpui_platform::application;

use crate::support::env;

struct Label {
    text: String,
}

impl Render for Label {
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement {
        div()
            .size_full()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .text_3xl()
            .child(self.text.clone())
    }
}

pub fn run() {
    application().run(|cx: &mut App| {
        cx.open_window(WindowOptions::default(), |_window, cx| {
            cx.new(|_cx| Label { text: env("TEXT") })
        })
        .detach_and_log_err(cx);
    });
}
