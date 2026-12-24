//! What the test apps share. The tester plays the user: it tells an app what to
//! show through environment variables, looks at its window, and reads what the
//! app prints.
//!
//! The framework grows, so apps look a little different at each stage. A line
//! that ends in `//@2-6` is only there while the newest stage is one of 2 to 6.
//! `//@real` lines are for the real gpui crate.
#![allow(dead_code)]

use std::str::FromStr;

use gpui::{App, Application}; //@1-1
use gpui::{App, Application, Render}; //@2+
use gpui::{App, InteractiveElement, Render, Stateful, Styled, WindowOptions, prelude::*}; //@real

/// Starts every line that a test app prints itself. Other lines come from the
/// learner's code.
const MARK: &str = "\x1f";

pub fn say(line: impl std::fmt::Display) {
    println!("{MARK}{line}");
}

pub fn env<T: FromStr>(name: &str) -> T {
    let value = std::env::var(name).unwrap_or_default();
    value.parse().unwrap_or_else(|_| panic!("the tester set {name} to {value:?}"))
}

/// Starts an app that opens a window.
pub fn open() { //@1-1
    Application::new().run(|cx: &mut App| cx.open_window()); //@1-1
} //@1-1
pub fn open(view: impl Render + 'static) { //@2+
    Application::new().run(|cx: &mut App| { //@2+
        let view = cx.new(view); //@7+
        cx.open_window(view); //@2+
    }); //@2+
} //@2+
pub fn open(view: impl Render + 'static) { //@real
    gpui_platform::application().run(|cx: &mut App| { //@real
        cx.open_window(WindowOptions::default(), |_window, cx| cx.new(|_cx| view)) //@real
            .detach_and_log_err(cx); //@real
    }); //@real
} //@real

// The box that fills the window. Real GPUI needs a few more words for what
// this framework does by default.
pub fn root() -> gpui::Div { //@2+
    gpui::div() //@2+
} //@2+
pub fn root() -> Stateful<gpui::Div> { //@real
    gpui::div().id("root").size_full().flex().text_3xl() //@real
} //@real
