use crate::{Context, Window};

/// A view: something that can say what a window should show.
pub trait Render: 'static + Sized {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement;
}

/// Anything that can become an element. The only element so far is `Div`.
pub trait IntoElement: Sized {
    fn into_element(self) -> Div;
}

impl IntoElement for Div {
    fn into_element(self) -> Div {
        self
    }
}

/// A box. It only describes what to draw: the window does the drawing.
#[derive(Default)]
pub struct Div {}

pub fn div() -> Div {
    Div::default()
}
