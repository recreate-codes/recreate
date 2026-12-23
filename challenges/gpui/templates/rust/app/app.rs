use std::rc::Rc;

use crate::Platform;

/// All of the application's state.
pub struct App {
    #[allow(dead_code)] // the app asks nothing of its platform until stage 7
    platform: Rc<dyn Platform>,
}

impl App {
    /// An app on this platform.
    pub fn with_platform(platform: Rc<dyn Platform>) -> Self {
        Self { platform }
    }

    /// Lends the app to `f` and returns what `f` returns.
    pub fn update<R>(&mut self, f: impl FnOnce(&mut App) -> R) -> R {
        f(self)
    }
}
