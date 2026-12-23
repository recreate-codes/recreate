use crate::support::*;

struct Document {
    name: String,
    _dropped: OnDrop,
}

/// Opens a document, and returns what on_release returned.
fn open(cx: &mut App, name: &str, log: &Log) -> (Entity<Document>, Subscription) {
    let document = cx.new(|_| Document {
        name: name.to_string(),
        _dropped: OnDrop(log.clone(), "dropped"),
    });
    let releases = log.clone();
    let subscription = document.update(cx, |_, cx| {
        cx.on_release(move |document, _| releases.add(format!("released {}", document.name)))
    });
    (document, subscription)
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();
    let (name, renamed) = (word(), word());

    step(format!(
        "create a document called {name:?}, register on_release and detach the Subscription"
    ));
    let document = app.update(|cx| {
        let (document, subscription) = open(cx, &name, &log);
        subscription.detach();
        document
    });
    expect("the log", log.take(), vec![])?;

    step(format!(
        "rename it to {renamed:?}, then drop its last handle"
    ));
    app.update(|cx| document.update(cx, |document, _| document.name = renamed.clone()));
    drop(document);
    app.update(|_| {});
    let want = vec![format!("released {renamed}"), "dropped".to_string()];
    expect("the log", log.take(), want)?;

    step("keep the Subscription in a variable, then drop the document");
    let (document, subscription) = app.update(|cx| open(cx, "kept", &log));
    drop(document);
    app.update(|_| {});
    expect("the log", log.take(), lines(["released kept", "dropped"]))?;
    drop(subscription);

    step("drop the Subscription first, then the document");
    let (document, subscription) = app.update(|cx| open(cx, "cancelled", &log));
    drop(subscription);
    drop(document);
    app.update(|_| {});
    expect("the log", log.take(), lines(["dropped"]))?;

    step("drop a folder that holds the only handle to a document");
    struct Folder(#[allow(dead_code)] Entity<Document>);
    let folder = app.update(|cx| {
        let (document, subscription) = open(cx, "inner", &log);
        subscription.detach();
        cx.new(|_| Folder(document))
    });
    app.update(move |_| drop(folder));
    expect("the log", log.take(), lines(["released inner", "dropped"]))
}
