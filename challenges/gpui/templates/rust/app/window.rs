use std::marker::PhantomData;

/// How a window should open. There is nothing to choose yet.
#[derive(Default)]
pub struct WindowOptions {}

/// Refers to an open window that shows a `V`.
pub struct WindowHandle<V> {
    #[allow(dead_code)]
    view: PhantomData<V>,
}

pub struct Window {}
