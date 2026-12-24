use gpui::{App, Context, Window, WindowOptions, div, prelude::*, rgb};
use gpui_platform::application;

use crate::support::{env, say};

struct Counter {
    count: usize,
    notify_every: usize,
}

impl Render for Counter {
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        say("render");
        div()
            .id("counter")
            .size_full()
            .flex()
            .items_center()
            .justify_center()
            .bg(rgb(env("BG")))
            .text_color(rgb(env("FG")))
            .text_3xl()
            .child(format!("Count: {}", self.count))
            .on_click(cx.listener(|this, _event, _window, cx| {
                this.count += 1;
                say(format!("count is now {}", this.count));
                if this.count % this.notify_every == 0 {
                    cx.notify();
                }
            }))
    }
}

pub fn run() {
    application().run(|cx: &mut App| {
        cx.open_window(WindowOptions::default(), |_window, cx| {
            cx.new(|_cx| Counter { count: env("COUNT"), notify_every: env("NOTIFY_EVERY") })
        })
        .detach_and_log_err(cx);
    });
}
