//! Views the window checks show.

use crate::support::*;

/// Counts how often it is rendered.
pub struct Counter {
    pub value: i64,
    pub renders: Log,
}

impl Counter {
    pub fn new(value: i64, renders: &Log) -> Self {
        Self {
            value,
            renders: renders.clone(),
        }
    }
}

#[cfg(feature = "root-view")]
impl Render for Counter {
    fn render(&mut self, _: &mut Window, _: &mut Context<Self>) -> impl IntoElement {
        self.renders.add(format!("render {}", self.value));
        Empty
    }
}
