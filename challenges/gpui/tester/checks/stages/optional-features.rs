use std::{cell::RefCell, rc::Rc};

use crate::{
    fake::{BarePlatform, FakePlatform},
    support::*,
    views::Counter,
};

type Slot<T> = Rc<RefCell<Option<T>>>;

pub fn run() -> Check {
    let text = word();

    step(format!(
        "copy {text:?} on a platform with a clipboard, and paste it"
    ));
    let platform = FakePlatform::new();
    let pasted: Slot<(Option<String>, Option<String>)> = Rc::default();
    let (out, copied) = (pasted.clone(), text.clone());
    Application::with_platform(platform.clone()).run(move |cx: &mut App| {
        let before = cx.read_from_clipboard().and_then(|item| item.text());
        cx.write_to_clipboard(ClipboardItem::new_string(copied));
        let after = cx.read_from_clipboard().and_then(|item| item.text());
        out.replace(Some((before, after)));
    });
    let (before, after) = pasted
        .take()
        .ok_or("Application::run never called its closure")?;
    expect("the clipboard before", before, None)?;
    expect("the clipboard after", after, Some(text.clone()))?;
    let stored = platform
        .clipboard
        .borrow()
        .as_ref()
        .and_then(|item| item.text());
    expect("the platform's own clipboard", stored, Some(text))?;

    step("in the same process, start an app on a platform with no clipboard and no windows");
    let results: Slot<(Option<String>, bool, bool)> = Rc::default();
    let out = results.clone();
    Application::with_platform(Rc::new(BarePlatform)).run(move |cx: &mut App| {
        cx.write_to_clipboard(ClipboardItem::new_string("lost".into()));
        let pasted = cx.read_from_clipboard().and_then(|item| item.text());
        let window = cx.open_window(WindowOptions::default(), |_, cx| {
            cx.new(|_| Counter::new(0, &Log::default()))
        });
        // The app is still usable after both failed.
        let entity = cx.new(|_| 1);
        out.replace(Some((pasted, window.is_err(), *entity.read(cx) == 1)));
    });
    let (pasted, refused, usable) = results
        .take()
        .ok_or("Application::run never called its closure")?;
    expect("the clipboard", pasted, None)?;
    expect("cx.open_window(..).is_err()", refused, true)?;
    expect("the app still works", usable, true)
}
