use crate::support::*;

struct Document {
    name: String,
    _dropped: OnDrop,
}

fn open(cx: &mut App, name: &str, log: &Log) -> Entity<Document> {
    let (name, log) = (name.to_string(), log.clone());
    cx.new(|cx: &mut Context<Document>| {
        let releases = log.clone();
        cx.on_release(move |document, _| releases.add(format!("released {}", document.name)))
            .detach();
        Document {
            name,
            _dropped: OnDrop(log, "dropped"),
        }
    })
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let log = Log::default();
    let name = word();

    step(format!(
        "create a document called {name:?}, clone its handle, and downgrade one"
    ));
    let first = app.update(|cx| open(cx, &name, &log));
    let second = first.clone();
    let weak = first.downgrade();
    expect(
        "weak.upgrade() == first",
        weak.upgrade() == Some(first.clone()),
        true,
    )?;

    step("drop the first handle");
    drop(first);
    app.update(|_| {});
    expect("callbacks and drops so far", log.take(), vec![])?;
    let renamed = word();
    let result = app.update(|cx| weak.update(cx, |document, _| document.name = renamed.clone()));
    expect("weak.update(..).is_ok()", result.is_ok(), true)?;

    step("drop the last handle, and let an update finish");
    drop(second);
    app.update(|_| {});
    let want = vec![format!("released {renamed}"), "dropped".to_string()];
    expect("callbacks and drops", log.take(), want)?;
    expect("weak.upgrade().is_none()", weak.upgrade().is_none(), true)?;
    let result = app.update(|cx| weak.update(cx, |_, _| ()));
    expect("weak.update(..).is_err()", result.is_err(), true)?;

    step("create and drop a document inside one update");
    let during = app.update(|cx| {
        drop(open(cx, "draft", &log));
        log.take()
    });
    expect("callbacks and drops before the update ends", during, vec![])?;
    expect(
        "callbacks and drops after it",
        log.take(),
        lines(["released draft", "dropped"]),
    )?;

    step("drop an entity that holds the only handle to another");
    struct Folder(#[allow(dead_code)] Entity<Document>);
    let folder = app.update(|cx| {
        let document = open(cx, "inner", &log);
        cx.new(|_| Folder(document))
    });
    app.update(|_| {});
    expect(
        "callbacks and drops while the folder exists",
        log.take(),
        vec![],
    )?;
    app.update(move |_| drop(folder));
    expect(
        "callbacks and drops",
        log.take(),
        lines(["released inner", "dropped"]),
    )
}
