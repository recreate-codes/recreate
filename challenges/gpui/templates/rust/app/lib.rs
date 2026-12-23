//! Your own GPUI: a UI library that doesn't know which platform it runs on.
//!
//! The tests are Rust programs that use this crate by its public names, so
//! names and signatures matter. Each stage page lists the new ones.
//!
//! Stage 1 needs an `App` that owns entities, an `Entity<T>` handle, and a
//! `Context<T>`:
//!
//!     let mut app = App::with_platform(HeadlessPlatform::new());
//!     let counter = app.update(|cx| cx.new(|_| Counter { count: 1 }));
//!     app.update(|cx| assert_eq!(counter.read(cx).count, 1));

use std::rc::Rc;

/// Everything the app needs from the system it runs on. That's nothing yet:
/// methods arrive in module 2.
pub trait Platform: 'static {}

/// A stand-in, not a real platform: there is no operating system behind it, and
/// no screen. It lets an app exist before there is anything to run it on.
pub struct HeadlessPlatform {}

impl HeadlessPlatform {
    pub fn new() -> Rc<Self> {
        Rc::new(HeadlessPlatform {})
    }
}

impl Platform for HeadlessPlatform {}

/// Owns all of the application's state.
pub struct App {
    #[allow(dead_code)] // the app asks nothing of its platform until module 2
    platform: Rc<dyn Platform>,
}

impl App {
    pub fn with_platform(platform: Rc<dyn Platform>) -> Self {
        App { platform }
    }

    /// Lends the app to `f` and returns what `f` returns.
    pub fn update<R>(&mut self, f: impl FnOnce(&mut App) -> R) -> R {
        f(self)
    }
}
