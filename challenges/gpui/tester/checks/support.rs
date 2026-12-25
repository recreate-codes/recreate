//! What the test apps share. The tester plays the user: it tells an app what to
//! show through environment variables, looks at its window, and reads what the
//! app prints.
//!
//! The framework grows, so apps look a little different at each stage. A line
//! that ends in `//@4-8` is only there while the newest stage is one of 4 to 8.
//! `//@real` lines are for the real gpui crate.
#![allow(dead_code)]

use std::str::FromStr;

use gpui::{App, Application}; //@1-2
use gpui::{App, Application, Rgba}; //@3-3
use gpui::{App, Application, Render}; //@4-21
use gpui::{App, Application, Entity, Render}; //@22+
use gpui::{App, Entity, InteractiveElement, Render, Stateful, Styled, WindowOptions, prelude::*}; //@real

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
pub fn open() { //@1-2
    Application::new().run(|cx: &mut App| cx.open_window()); //@1-2
} //@1-2
pub fn open(color: Rgba) { //@3-3
    Application::new().run(|cx: &mut App| cx.open_window(color)); //@3-3
} //@3-3
pub fn open(view: impl Render + 'static) { //@4+
    Application::new().run(|cx: &mut App| { //@4+
        let view = cx.new(view); //@9+
        cx.open_window(view); //@4+
    }); //@4+
} //@4+
pub fn open(view: impl Render + 'static) { //@real
    gpui_platform::application().run(|cx: &mut App| { //@real
        cx.open_window(WindowOptions::default(), |_window, cx| cx.new(|_cx| view)) //@real
            .detach_and_log_err(cx); //@real
    }); //@real
} //@real

/// Starts an app that opens a window with the view that `build` makes.
pub fn open_with<V: Render + 'static>(build: impl FnOnce(&mut App) -> Entity<V> + 'static) { //@22+
    Application::new().run(|cx: &mut App| { //@22+
        let view = build(cx); //@22+
        cx.open_window(view); //@22+
    }); //@22+
} //@22+
pub fn open_with<V: Render + 'static>(build: impl FnOnce(&mut App) -> Entity<V> + 'static) { //@real
    gpui_platform::application().run(|cx: &mut App| { //@real
        cx.open_window(WindowOptions::default(), |_window, cx| build(cx)) //@real
            .detach_and_log_err(cx); //@real
    }); //@real
} //@real

pub fn create<T: 'static>(cx: &mut App, value: T) -> Entity<T> { //@22+
    cx.new(value) //@22+
} //@22+
pub fn create<T: 'static>(cx: &mut App, value: T) -> Entity<T> { //@real
    cx.new(|_cx| value) //@real
} //@real

// The box that fills the window. Real GPUI needs a few more words for what
// this framework does by default.
pub fn root() -> gpui::Div { //@4+
    gpui::div() //@4+
} //@4+
pub fn root() -> Stateful<gpui::Div> { //@real
    gpui::div().id("root").size_full().flex().text_3xl() //@real
} //@real

// A box in the window. Its name is only for real GPUI, which needs one to tell
// apart the boxes that listen to the mouse.
pub fn div(_name: &'static str) -> gpui::Div { //@12+
    gpui::div() //@12+
} //@12+
pub fn div(name: &'static str) -> Stateful<gpui::Div> { //@real
    gpui::div().id(name).flex() //@real
} //@real

// Real GPUI has a type for sizes.
pub fn px(size: f32) -> f32 { //@12+
    size //@12+
} //@12+
pub use gpui::px; //@real
