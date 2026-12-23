//! Your own GPUI: a UI library that doesn't know which platform it runs on.
//!
//! The tests are Rust programs that use this crate by its public names, so
//! names and signatures matter. Each stage page lists the new ones.
//!
//! Stage 1 needs an `App` that owns entities, an `Entity<T>` handle, and a
//! `Context<T>`:
//!
//!     let mut app = App::without_platform();
//!     let counter = app.update(|cx| cx.new(|_| Counter { count: 1 }));
//!     app.update(|cx| assert_eq!(counter.read(cx).count, 1));

/// Owns all of the application's state.
pub struct App {}

impl App {
    /// An app that can hold entities but can't open windows.
    pub fn without_platform() -> Self {
        App {}
    }

    /// Lends the app to `f` and returns what `f` returns.
    pub fn update<R>(&mut self, f: impl FnOnce(&mut App) -> R) -> R {
        f(self)
    }
}
