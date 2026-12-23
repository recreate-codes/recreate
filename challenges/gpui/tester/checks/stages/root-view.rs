use std::{cell::RefCell, rc::Rc};

use crate::{fake::FakePlatform, support::*, views::Counter};

/// Reads another entity while it renders.
struct Label {
    text: Entity<String>,
    log: Log,
}

impl Render for Label {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let text = self.text.read(cx);
        self.log
            .add(format!("{text} in {:?}", window.viewport_size()));
        Empty
    }
}

pub fn run() -> Check {
    let platform = FakePlatform::new();
    let result: Rc<RefCell<Option<Check>>> = Rc::default();
    let (n, text) = (random(1, 99), word());
    let (width, height) = (random(200, 900) as f32, random(200, 900) as f32);

    step(format!("open a window that shows Counter({n})"));
    let out = result.clone();
    Application::with_platform(platform).run(move |cx: &mut App| {
        let mut check = || -> Check {
            let log = Log::default();
            let window = cx
                .open_window(WindowOptions::default(), |_, cx| {
                    log.add("built");
                    cx.new(|_| Counter::new(n, &log))
                })
                .map_err(|e| format!("cx.open_window failed: {e}"))?;
            let want = vec!["built".to_string(), format!("render {n}")];
            expect("the log once it is open", log.take(), want)?;

            step("window.update still reaches the view after it was rendered");
            let value = window.update(cx, |view, _, _| view.value);
            expect("the counter", value.ok(), Some(n))?;

            step(format!(
                "open a {width} x {height} window whose view reads {text:?} from another entity"
            ));
            let size = size(px(width), px(height));
            let options = WindowOptions {
                size,
                ..Default::default()
            };
            cx.open_window(options, |_, cx| {
                let text = cx.new(|_| text.clone());
                cx.new(|_| Label {
                    text,
                    log: log.clone(),
                })
            })
            .map_err(|e| format!("cx.open_window failed: {e}"))?;
            expect("the log", log.take(), vec![format!("{text} in {size:?}")])
        };
        out.replace(Some(check()));
    });
    result
        .take()
        .unwrap_or(Err("Application::run never called its closure".into()))
}
