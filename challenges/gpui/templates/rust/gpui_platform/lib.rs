//! Real GPUI keeps the code for each operating system in this crate. Yours is
//! inside `gpui` for now, and moves here in a later module.

/// Every GPUI app starts with this function.
pub fn application() -> gpui::Application {
    gpui::Application::new()
}
