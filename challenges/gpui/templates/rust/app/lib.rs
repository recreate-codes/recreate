//! A UI library with the same API as Zed's GPUI.

mod app;
mod element;
mod entity;
mod task;
mod window;

pub use app::*;
pub use element::*;
pub use entity::*;
pub use task::*;
pub use window::*;

/// What most files of an app need: `use gpui::prelude::*;`
pub mod prelude {
    pub use crate::{Context, IntoElement, Render};
}
