use crate::{fake::FakePlatform, support::*};

/// A small note-taking app, written only against the core.
struct Notes {
    text: String,
    log: Log,
}
struct Saved(usize);
impl EventEmitter<Saved> for Notes {}

impl Render for Notes {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let clipboard = cx.read_from_clipboard().and_then(|item| item.text());
        self.log.add(format!(
            "render {:?} at {:?}, clipboard {clipboard:?}",
            self.text,
            window.viewport_size()
        ));
        Empty
    }
}

fn start(cx: &mut App, text: String, log: &Log) {
    let options = WindowOptions {
        size: size(px(640.), px(480.)),
        ..Default::default()
    };
    let log = log.clone();
    let opened = cx.open_window(options, move |window, cx| {
        let view = cx.new(|cx: &mut Context<Notes>| {
            // Every resize copies the note and "saves" it.
            cx.observe_window_bounds(window, |this, window, cx| {
                this.text.push('!');
                cx.write_to_clipboard(ClipboardItem::new_string(this.text.clone()));
                cx.emit(Saved(this.text.len()));
                cx.notify();
                window.set_window_title(&this.text);
            })
            .detach();
            let released = log.clone();
            cx.on_release(move |this, _| released.add(format!("released {:?}", this.text)))
                .detach();
            Notes {
                text,
                log: log.clone(),
            }
        });
        let this = view.clone();
        cx.new(|cx: &mut Context<()>| {
            let keep = cx.entity();
            let log = log.clone();
            cx.subscribe(&this, move |_, _, event: &Saved, _| {
                let _ = &keep;
                log.add(format!("saved {} bytes", event.0));
            })
            .detach();
        });
        view
    });
    if let Err(error) = opened {
        panic!("cx.open_window failed: {error}");
    }
}

pub fn run() -> Check {
    let text = word();
    let sizes = [0, 1].map(|_| size(px(random(300, 900) as f32), px(random(300, 900) as f32)));

    step("run a note-taking app on the tester's platform");
    let fake_log = Log::default();
    let platform = FakePlatform::new();
    let (note, log) = (text.clone(), fake_log.clone());
    Application::with_platform(platform.clone()).run(move |cx: &mut App| start(cx, note, &log));
    let window = platform.window(0)?;
    for size in sizes {
        window.set_size(size, 2.)?;
        window.refresh()?;
    }
    fake_log.add(format!("title {:?}", window.0.borrow().title));
    platform.end()?;
    let on_fake = fake_log.take();

    step("run the same app on your headless platform");
    let headless_log = Log::default();
    let cx = TestAppContext::single();
    cx.update(|cx| start(cx, text.clone(), &headless_log));
    let handle = cx
        .update(|cx| cx.windows().first().copied())
        .ok_or("the app has no window")?;
    let visual = VisualTestContext::from_window(handle, &cx);
    for size in sizes {
        visual.simulate_resize(size);
        cx.run_frame();
    }
    headless_log.add(format!(
        "title {:?}",
        visual.window_title().unwrap_or_default()
    ));
    cx.quit();
    let on_headless = headless_log.take();

    let (first, second) = (format!("{text}!"), format!("{text}!!"));
    let want = vec![
        format!(
            "render {text:?} at {:?}, clipboard None",
            size(px(640.), px(480.))
        ),
        format!("saved {} bytes", first.len()),
        format!(
            "render {first:?} at {:?}, clipboard Some({first:?})",
            sizes[0]
        ),
        format!("saved {} bytes", second.len()),
        format!(
            "render {second:?} at {:?}, clipboard Some({second:?})",
            sizes[1]
        ),
        format!("title {second:?}"),
        format!("released {second:?}"),
    ];
    expect(
        "the app's log on the tester's platform",
        on_fake,
        want.clone(),
    )?;
    expect("the app's log on your headless platform", on_headless, want)?;
    expect(
        "windows left after quitting",
        cx.update(|cx| cx.windows().len()),
        0,
    )
}
