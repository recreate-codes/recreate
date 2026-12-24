use crate::{Entity, Render, Task, Window, WindowHandle, WindowOptions};

/// An app that hasn't started yet.
#[derive(Default)]
pub struct Application {}

impl Application {
    pub fn new() -> Self {
        Self::default()
    }

    /// Starts the app, and returns when it ends. The closure opens the first
    /// window.
    pub fn run<F>(self, on_finish_launching: F)
    where
        F: 'static + FnOnce(&mut App),
    {
        // Stage 1 starts here.
        let _ = on_finish_launching;
    }
}

/// Everything your app can reach from its closures, usually called `cx`.
pub struct App {}

impl App {
    /// Opens a window that shows the view `build_root_view` returns.
    pub fn open_window<V: 'static + Render>(
        &mut self,
        options: WindowOptions,
        build_root_view: impl FnOnce(&mut Window, &mut App) -> Entity<V> + 'static,
    ) -> Task<anyhow::Result<WindowHandle<V>>> {
        let _ = (options, build_root_view);
        Task::new()
    }
}
