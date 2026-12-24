pub fn run() {
    crate::support::open(); //@1-1
    crate::support::open(Empty); //@2+
    crate::support::open(Empty); //@real
}

struct Empty; //@2+
struct Empty; //@real

impl gpui::Render for Empty { //@2+
    fn render(&mut self) -> gpui::Div { //@2-6
    fn render(&mut self, _cx: &mut gpui::Context<Self>) -> gpui::Div { //@7+
        gpui::div() //@2+
    } //@2+
} //@2+
impl gpui::Render for Empty { //@real
    fn render(&mut self, _window: &mut gpui::Window, _cx: &mut gpui::Context<Self>) -> impl gpui::IntoElement { //@real
        gpui::div() //@real
    } //@real
} //@real
