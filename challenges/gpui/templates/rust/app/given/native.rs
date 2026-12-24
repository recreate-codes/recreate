//! Opens a real window on macOS, Windows and Linux. It uses two crates:
//! `winit` opens the window and hears about clicks, and `softbuffer` shows an
//! array of pixels in it.

use std::{num::NonZeroU32, rc::Rc};

use softbuffer::Surface;
use winit::{
    application::ApplicationHandler,
    event::{ElementState, MouseButton, WindowEvent},
    event_loop::{ActiveEventLoop, EventLoop},
    window::WindowId,
};

/// Something that happened to the window.
pub enum Event<'a> {
    /// The window needs a picture. Put it in the frame's pixels.
    Draw(Frame<'a>),
    /// The user pressed and released the left mouse button.
    Click,
}

/// The picture you are drawing.
pub struct Frame<'a> {
    /// All pixels, row by row, from the top left. Each is a color such as
    /// `0x1f6feb`.
    pub pixels: &'a mut [u32],
    pub width: usize,
    pub height: usize,
    /// How many of these pixels make one pixel of your app. It's 2 on most Macs.
    pub scale: f32,
}

impl Frame<'_> {
    /// One pixel, or `None` if there is no such pixel in the window.
    pub fn pixel(&mut self, x: i32, y: i32) -> Option<&mut u32> {
        let (x, y) = (usize::try_from(x).ok()?, usize::try_from(y).ok()?);
        if x < self.width {
            self.pixels.get_mut(y * self.width + x)
        } else {
            None
        }
    }
}

/// The window on the screen.
pub struct NativeWindow {
    window: Rc<winit::window::Window>,
}

impl NativeWindow {
    /// Asks for a new `Event::Draw`. It comes a moment later.
    pub fn request_redraw(&self) {
        self.window.request_redraw();
    }
}

/// Opens a window, and calls `on_event` whenever something happens to it.
/// Returns when the user closes the window.
pub fn open_window(on_event: impl FnMut(&NativeWindow, Event)) {
    let event_loop = EventLoop::new().expect("could not connect to the screen");
    let mut running = Running {
        on_event,
        open: None,
        mouse_down: false,
    };
    event_loop
        .run_app(&mut running)
        .expect("the window stopped working");
}

struct Running<F> {
    on_event: F,
    open: Option<(NativeWindow, Surface<Window, Window>)>,
    mouse_down: bool,
}

type Window = Rc<winit::window::Window>;

impl<F: FnMut(&NativeWindow, Event)> ApplicationHandler for Running<F> {
    fn resumed(&mut self, event_loop: &ActiveEventLoop) {
        if self.open.is_some() {
            return;
        }
        let attributes = winit::window::Window::default_attributes().with_title("gpui");
        let window = event_loop
            .create_window(attributes)
            .expect("could not open a window");
        let window = Rc::new(window);
        let context = softbuffer::Context::new(window.clone()).expect("could not reach the screen");
        let surface = Surface::new(&context, window.clone()).expect("could not draw in the window");
        self.open = Some((NativeWindow { window }, surface));
    }

    fn window_event(&mut self, event_loop: &ActiveEventLoop, _: WindowId, event: WindowEvent) {
        let Some((native, surface)) = &mut self.open else {
            return;
        };
        match event {
            WindowEvent::CloseRequested => event_loop.exit(),
            WindowEvent::Resized(_) => native.request_redraw(),
            WindowEvent::RedrawRequested => {
                let size = native.window.inner_size();
                let (Some(width), Some(height)) =
                    (NonZeroU32::new(size.width), NonZeroU32::new(size.height))
                else {
                    return; // the window is minimized
                };
                surface
                    .resize(width, height)
                    .expect("could not resize the picture");
                let mut pixels = surface.buffer_mut().expect("could not get the pixels");
                pixels.fill(0);
                let frame = Frame {
                    pixels: &mut pixels,
                    width: size.width as usize,
                    height: size.height as usize,
                    scale: native.window.scale_factor() as f32,
                };
                (self.on_event)(native, Event::Draw(frame));
                pixels.present().expect("could not show the pixels");
            }
            WindowEvent::MouseInput {
                state,
                button: MouseButton::Left,
                ..
            } => {
                let was_down =
                    std::mem::replace(&mut self.mouse_down, state == ElementState::Pressed);
                if was_down && state == ElementState::Released {
                    (self.on_event)(native, Event::Click);
                }
            }
            _ => {}
        }
    }
}
