pub fn run() {
    crate::support::open(); //@1-2
    crate::support::open(gpui::rgb(0)); //@3-3
    crate::support::open(Empty); //@4+
    crate::support::open(Empty); //@real
}

struct Empty; //@4+
struct Empty; //@real

impl gpui::Render for Empty { //@4+
    fn render(&mut self) -> gpui::Div { //@4-8
    fn render(&mut self, _cx: &mut gpui::Context<Self>) -> gpui::Div { //@9+
        gpui::div() //@4+
    } //@4+
} //@4+
impl gpui::Render for Empty { //@real
    fn render(&mut self, _window: &mut gpui::Window, _cx: &mut gpui::Context<Self>) -> impl gpui::IntoElement { //@real
        gpui::div() //@real
    } //@real
} //@real
