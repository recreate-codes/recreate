use gpui::{App, Context, Window, WindowOptions, div, prelude::*};
use gpui_platform::application;

struct Empty;

impl Render for Empty {
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement {
        div()
    }
}

pub fn run() {
    application().run(|cx: &mut App| {
        crate::support::say("the app started");
        cx.open_window(WindowOptions::default(), |_window, cx| cx.new(|_cx| Empty))
            .detach_and_log_err(cx);
    });
}
