//! A stand-in, not a real platform: there is no operating system behind it, and
//! no screen.

use std::rc::Rc;

use crate::Platform;

#[derive(Default)]
pub struct HeadlessPlatform {}

impl HeadlessPlatform {
    pub fn new() -> Rc<Self> {
        Rc::new(Self::default())
    }
}

impl Platform for HeadlessPlatform {}
