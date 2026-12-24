/// An app that hasn't started yet.
pub struct Application {}

impl Application {
    pub fn new() -> Self {
        Self {}
    }

    /// Starts the app: calls `start`, which says what the app does.
    pub fn run(self, start: impl FnOnce(&mut App)) {
        start(&mut App {});
    }
}

/// An app that is running. Apps usually call it `cx`.
pub struct App {}

impl App {
    /// Opens a window.
    pub fn open_window(&mut self) {
        // Stage 1: open a window here.
    }
}
