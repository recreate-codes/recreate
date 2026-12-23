//! The tester's own platform. It isn't Linux, macOS or Windows, and the
//! learner's core has never seen it. Methods appear with the stage that adds
//! them to the trait.

use std::{
    cell::{Cell, RefCell},
    rc::Rc,
};

use crate::support::*;

#[derive(Default)]
pub struct FakePlatform {
    pub log: Log,
    pub on_ready: RefCell<Option<Box<dyn FnOnce()>>>,
    pub on_quit: RefCell<Option<Box<dyn FnOnce()>>>,
    /// Calls on_ready inside `run`, like a desktop. Otherwise the check calls
    /// it after `run` has returned, like a browser.
    pub starts_at_once: bool,
    #[cfg(feature = "open-a-window")]
    pub windows: RefCell<Vec<FakeWindow>>,
    #[cfg(feature = "open-a-window")]
    pub refuses_windows: Cell<bool>,
    /// Calls on_quit inside `quit`, while the app is busy.
    pub quits_at_once: Cell<bool>,
    #[cfg(feature = "optional-features")]
    pub clipboard: RefCell<Option<ClipboardItem>>,
}

impl FakePlatform {
    pub fn new() -> Rc<Self> {
        Rc::new(Self {
            starts_at_once: true,
            ..Default::default()
        })
    }

    /// The system has finished starting.
    pub fn become_ready(&self) -> Check {
        let callback = self
            .on_ready
            .take()
            .ok_or("Platform::run was never called")?;
        callback();
        Ok(())
    }

    /// The system ends the app.
    pub fn end(&self) -> Check {
        let callback = self
            .on_quit
            .take()
            .ok_or("nothing was registered with Platform::on_quit")?;
        callback();
        Ok(())
    }

    #[cfg(feature = "open-a-window")]
    pub fn window(&self, index: usize) -> std::result::Result<FakeWindow, String> {
        let window = self.windows.borrow().get(index).cloned();
        window.ok_or("Platform::open_window was never called".into())
    }
}

impl Platform for FakePlatform {
    fn run(&self, on_ready: Box<dyn FnOnce()>) {
        self.log.add("run");
        if self.starts_at_once {
            on_ready();
        } else {
            self.on_ready.replace(Some(on_ready));
        }
    }

    fn quit(&self) {
        self.log.add("quit");
        if self.quits_at_once.get() {
            let callback = self.on_quit.take();
            if let Some(callback) = callback {
                callback();
            }
        }
    }

    fn on_quit(&self, callback: Box<dyn FnOnce()>) {
        self.on_quit.replace(Some(callback));
    }

    #[cfg(feature = "open-a-window")]
    fn open_window(
        &self,
        _: AnyWindowHandle,
        options: WindowOptions,
    ) -> gpui::Result<Box<dyn PlatformWindow>> {
        if self.refuses_windows.get() {
            return Err("this display is full".into());
        }
        let window = FakeWindow::default();
        {
            let mut state = window.0.borrow_mut();
            state.title = options.title;
            state.size = options.size;
            state.scale_factor = 1.5;
        }
        self.windows.borrow_mut().push(window.clone());
        Ok(Box::new(CoreWindow(window)))
    }

    #[cfg(feature = "optional-features")]
    fn read_clipboard(&self) -> Option<ClipboardItem> {
        self.clipboard.borrow().clone()
    }

    #[cfg(feature = "optional-features")]
    fn write_clipboard(&self, item: ClipboardItem) {
        self.clipboard.replace(Some(item));
    }
}

/// The least a platform can be: only the methods without a default.
#[cfg(feature = "open-a-window")]
pub struct BarePlatform;

#[cfg(feature = "open-a-window")]
impl Platform for BarePlatform {
    fn run(&self, on_ready: Box<dyn FnOnce()>) {
        on_ready();
    }
    fn quit(&self) {}
    fn on_quit(&self, _: Box<dyn FnOnce()>) {}
}

#[cfg(feature = "open-a-window")]
#[derive(Default)]
pub struct State {
    pub title: String,
    pub size: Size<Pixels>,
    pub scale_factor: f32,
    pub closed: bool,
    pub frame_scheduled: bool,
    pub on_resize: Option<Box<dyn FnMut(Size<Pixels>, f32)>>,
    pub on_should_close: Option<Box<dyn FnMut() -> bool>>,
    pub on_close: Option<Box<dyn FnOnce()>>,
    pub on_request_frame: Option<Box<dyn FnMut()>>,
}

/// The tester's end of a window.
#[cfg(feature = "open-a-window")]
#[derive(Clone, Default)]
pub struct FakeWindow(pub Rc<RefCell<State>>);

#[cfg(feature = "listen-to-the-platform")]
impl FakeWindow {
    /// The user drags the window's edge, or moves it to another display.
    pub fn set_size(&self, size: Size<Pixels>, scale_factor: f32) -> Check {
        let callback = {
            let mut state = self.0.borrow_mut();
            state.size = size;
            state.scale_factor = scale_factor;
            state.on_resize.take()
        };
        let mut callback =
            callback.ok_or("nothing was registered with PlatformWindow::on_resize")?;
        callback(size, scale_factor);
        self.0.borrow_mut().on_resize = Some(callback);
        Ok(())
    }

    /// The user clicks the close button. Returns what the app answered.
    pub fn ask_to_close(&self) -> std::result::Result<bool, String> {
        let callback = self.0.borrow_mut().on_should_close.take();
        let mut callback =
            callback.ok_or("nothing was registered with PlatformWindow::on_should_close")?;
        let answer = callback();
        self.0.borrow_mut().on_should_close = Some(callback);
        Ok(answer)
    }

    /// The system destroys the window.
    pub fn close(&self) -> Check {
        let callback = self.0.borrow_mut().on_close.take();
        callback.ok_or("nothing was registered with PlatformWindow::on_close")?();
        Ok(())
    }
}

#[cfg(feature = "draw-on-request")]
impl FakeWindow {
    /// The display is about to refresh. Calls on_request_frame whether or not
    /// a frame was scheduled, as some systems do.
    pub fn refresh(&self) -> Check {
        let callback = {
            let mut state = self.0.borrow_mut();
            state.frame_scheduled = false;
            state.on_request_frame.take()
        };
        let mut callback =
            callback.ok_or("nothing was registered with PlatformWindow::on_request_frame")?;
        callback();
        self.0.borrow_mut().on_request_frame = Some(callback);
        Ok(())
    }

    pub fn frame_scheduled(&self) -> bool {
        self.0.borrow().frame_scheduled
    }
}

/// The core's end of a window.
#[cfg(feature = "open-a-window")]
struct CoreWindow(FakeWindow);

#[cfg(feature = "open-a-window")]
impl Drop for CoreWindow {
    fn drop(&mut self) {
        self.0.0.borrow_mut().closed = true;
    }
}

#[cfg(feature = "open-a-window")]
impl PlatformWindow for CoreWindow {
    fn content_size(&self) -> Size<Pixels> {
        self.0.0.borrow().size
    }

    fn scale_factor(&self) -> f32 {
        self.0.0.borrow().scale_factor
    }

    fn set_title(&mut self, title: &str) {
        self.0.0.borrow_mut().title = title.into();
    }

    #[cfg(feature = "listen-to-the-platform")]
    fn on_resize(&self, callback: Box<dyn FnMut(Size<Pixels>, f32)>) {
        self.0.0.borrow_mut().on_resize = Some(callback);
    }

    #[cfg(feature = "listen-to-the-platform")]
    fn on_should_close(&self, callback: Box<dyn FnMut() -> bool>) {
        self.0.0.borrow_mut().on_should_close = Some(callback);
    }

    #[cfg(feature = "listen-to-the-platform")]
    fn on_close(&self, callback: Box<dyn FnOnce()>) {
        self.0.0.borrow_mut().on_close = Some(callback);
    }

    #[cfg(feature = "draw-on-request")]
    fn on_request_frame(&self, callback: Box<dyn FnMut()>) {
        self.0.0.borrow_mut().on_request_frame = Some(callback);
    }

    #[cfg(feature = "draw-on-request")]
    fn schedule_frame(&self) {
        self.0.0.borrow_mut().frame_scheduled = true;
    }

    /// Reports the new size before returning, as Windows and macOS do.
    #[cfg(feature = "re-entrant-callbacks")]
    fn resize(&mut self, size: Size<Pixels>) {
        let scale_factor = self.0.0.borrow().scale_factor;
        self.0.set_size(size, scale_factor).ok();
    }
}
