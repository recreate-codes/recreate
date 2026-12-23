use crate::support::*;

struct Document {
    _dropped: OnDrop,
}

fn open(cx: &mut App, log: &Log) -> Entity<Document> {
    let _dropped = OnDrop(log.clone(), "dropped");
    cx.new(|_| Document { _dropped })
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();

    step("create a document, clone its handle, and drop the first handle");
    let first = app.update(|cx| open(cx, &log));
    let second = first.clone();
    drop(first);
    app.update(|_| {});
    expect("documents dropped so far", log.take(), vec![])?;

    step("drop the last handle, and let an update finish");
    drop(second);
    app.update(|_| {});
    expect("documents dropped", log.take(), lines(["dropped"]))?;

    step("create and drop a document inside one update, with another update nested in it");
    let other = app.update(|cx| cx.new(|_| 0));
    let during = app.update(|cx| {
        drop(open(cx, &log));
        other.update(cx, |value, _| *value += 1);
        log.take()
    });
    expect(
        "documents dropped before the outer update ends",
        during,
        vec![],
    )?;
    expect("documents dropped after it", log.take(), lines(["dropped"]))?;

    step("drop a folder that holds the only handle to a document");
    struct Folder(#[allow(dead_code)] Entity<Document>);
    let folder = app.update(|cx| {
        let document = open(cx, &log);
        cx.new(|_| Folder(document))
    });
    app.update(|_| {});
    let so_far = log.take();
    expect("documents dropped while the folder exists", so_far, vec![])?;
    app.update(move |_| drop(folder));
    expect("documents dropped", log.take(), lines(["dropped"]))
}
