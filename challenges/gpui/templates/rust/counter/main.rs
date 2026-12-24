//! The app you build your library for. Start it with `cargo run`.
//!
//! It is an ordinary GPUI app. Each stage makes one more line of it work:
//! uncomment that line when you get there.

use gpui::{App, Context, Window, WindowOptions, div, prelude::*};
// use gpui::rgb; // stage 2
use gpui_platform::application;

struct Counter {
    #[allow(dead_code)] // until stage 3
    count: usize,
}

impl Render for Counter {
    #[allow(unused_variables)] // until stage 5
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        div()
        // .size_full().bg(rgb(0x1f6feb)) // stage 2
        // .text_color(rgb(0xffffff)).text_3xl() // stage 3
        // .child(format!("Count: {}", self.count)) // stage 3
        // .flex().items_center().justify_center() // stage 4
        // .id("counter") // stage 5
        // .on_click(cx.listener(|this, _event, _window, cx| {
        //     this.count += 1;
        //     println!("count is now {}", this.count);
        //     cx.notify(); // stage 6
        // }))
    }
}

fn main() {
    application().run(|cx: &mut App| {
        cx.open_window(WindowOptions::default(), |_window, cx| {
            cx.new(|_cx| Counter { count: 0 })
        })
        .detach_and_log_err(cx);
    });
}
