use gpui::{App, Application};

fn main() {
    Application::new().run(|cx: &mut App| {
        cx.open_window();
    });
}
