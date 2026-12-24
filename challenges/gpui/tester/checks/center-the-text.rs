use gpui::{App, Context, Window, WindowOptions, div, prelude::*, rgb};
use gpui_platform::application;

use crate::support::env;

struct Label {
    text: String,
    center_vertically: bool,
}

impl Render for Label {
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement {
        let mut label = div().size_full().flex().justify_center();
        if self.center_vertically {
            label = label.items_center();
        }
        label
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .text_3xl()
            .child(self.text.clone())
    }
}

pub fn run() {
    application().run(|cx: &mut App| {
        cx.open_window(WindowOptions::default(), |_window, cx| {
            cx.new(|_cx| Label { text: env("TEXT"), center_vertically: env("ITEMS_CENTER") })
        })
        .detach_and_log_err(cx);
    });
}
