use std::marker::PhantomData;

use crate::App;

/// Work that finishes later. Windows open after your closure returns, so
/// `open_window` can't return the window itself. A later module makes tasks
/// real: for now nobody can wait for one.
pub struct Task<T> {
    result: PhantomData<T>,
}

impl<T> Task<T> {
    pub(crate) fn new() -> Self {
        Self {
            result: PhantomData,
        }
    }

    /// Lets the work go on without anyone waiting for it.
    pub fn detach_and_log_err(self, _cx: &App) {}
}
