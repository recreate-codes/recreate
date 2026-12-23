use crate::support::*;

struct Document {
    name: String,
    _dropped: OnDrop,
}
struct Page {
    document: WeakEntity<Document>,
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();
    let (name, renamed) = (word(), word());

    step(format!(
        "create a document called {name:?}, and downgrade its handle"
    ));
    let document = app.update(|cx| {
        cx.new(|_| Document {
            name: name.clone(),
            _dropped: OnDrop(log.clone(), "dropped"),
        })
    });
    let weak = document.downgrade();
    let same = weak.upgrade() == Some(document.clone());
    expect("weak.upgrade() == Some(document)", same, true)?;

    step(format!("rename it to {renamed:?} with weak.update"));
    let result = app.update(|cx| {
        weak.update(cx, |document, _| {
            std::mem::replace(&mut document.name, renamed.clone())
        })
    });
    expect("what weak.update returned", result.ok(), Some(name))?;
    let now = app.update(|cx| document.read(cx).name.clone());
    expect("document.read(cx).name", now, renamed)?;

    step("create a page that keeps cx.weak_entity() of its document");
    let page = app.update(|cx| {
        document.update(cx, |_, cx| {
            let document = cx.weak_entity();
            cx.new(|_| Page { document })
        })
    });
    let same = app.update(|cx| page.read(cx).document.upgrade()) == Some(document.clone());
    expect("page's document.upgrade() == Some(document)", same, true)?;

    step("drop the last strong handle; the weak ones stay");
    drop(document);
    app.update(|_| {});
    expect("documents dropped", log.take(), lines(["dropped"]))?;
    expect("weak.upgrade().is_none()", weak.upgrade().is_none(), true)?;
    let gone = app.update(|cx| page.read(cx).document.upgrade().is_none());
    expect("page's document.upgrade().is_none()", gone, true)?;
    let result = app.update(|cx| weak.update(cx, |_, _| ()));
    expect("weak.update(..).is_err()", result.is_err(), true)
}
