use std::{
    cell::RefCell,
    ops::{Deref, DerefMut},
    rc::Rc,
};

use crate::App;

/// A value that an app shares between its parts, such as a view. For now it is
/// only a shared pointer.
pub struct Entity<T> {
    /// Empty while the closure of `cx.new` is still building the value.
    value: Rc<RefCell<Option<T>>>,
}

impl<T> Clone for Entity<T> {
    fn clone(&self) -> Self {
        Self {
            value: self.value.clone(),
        }
    }
}

impl App {
    /// Creates an entity from the value that `build` returns.
    #[allow(clippy::new_ret_no_self, clippy::wrong_self_convention)]
    pub fn new<T: 'static>(&mut self, build: impl FnOnce(&mut Context<T>) -> T) -> Entity<T> {
        let entity = Entity {
            value: Rc::new(RefCell::new(None)),
        };
        let value = build(&mut Context {
            app: self,
            entity: entity.clone(),
        });
        *entity.value.borrow_mut() = Some(value);
        entity
    }
}

impl<T: 'static> Entity<T> {
    /// Lends the value to `f`, which may change it.
    pub fn update<R>(&self, cx: &mut App, f: impl FnOnce(&mut T, &mut Context<T>) -> R) -> R {
        let mut value = self.value.borrow_mut();
        let value = value.as_mut().expect("this entity is still being built");
        f(
            value,
            &mut Context {
                app: cx,
                entity: self.clone(),
            },
        )
    }
}

/// The app, as seen by one entity. Everything you can do with an `App` works on
/// a `Context` too.
pub struct Context<'a, T> {
    app: &'a mut App,
    #[allow(dead_code)] // until stage 5
    entity: Entity<T>,
}

impl<T> Deref for Context<'_, T> {
    type Target = App;

    fn deref(&self) -> &App {
        self.app
    }
}

impl<T> DerefMut for Context<'_, T> {
    fn deref_mut(&mut self) -> &mut App {
        self.app
    }
}
