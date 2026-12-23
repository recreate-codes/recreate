//! A small, platform-independent UI library.
//!
//! Everything except `headless` is the core. The core only talks to an
//! operating system through the traits in `platform`.

mod app;
mod headless;
mod platform;

pub use app::*;
pub use headless::*;
pub use platform::*;
