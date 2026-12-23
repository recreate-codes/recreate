use crate::support::*;

struct Folder {
    name: String,
    file: Option<Entity<File>>,
}
struct File {
    folder: Entity<Folder>,
    size: i64,
}

pub fn run() -> Check {
    #[allow(unused_mut)]
    let mut app = new_app();
    let (name, n) = (word(), random(1, 999));

    step(format!(
        "create Folder({name:?}), whose closure creates a File that knows its folder"
    ));
    let folder = app.update(|cx| {
        cx.new(|cx: &mut Context<Folder>| {
            let folder = cx.entity();
            Folder {
                name: name.clone(),
                file: Some(cx.new(|_| File { folder, size: 0 })),
            }
        })
    });
    let file = app.update(|cx| folder.read(cx).file.clone());
    let file = file.ok_or("the folder lost its file")?;
    app.update(|cx| {
        expect(
            "file's folder == folder",
            file.read(cx).folder == folder,
            true,
        )?;
        let seen = file.read(cx).folder.read(cx).name.clone();
        expect("file's folder's name", seen, name.clone())
    })?;

    step("ask for cx.entity() in an update");
    let same = app.update(|cx| file.update(cx, |_, cx: &mut Context<File>| cx.entity()));
    expect("cx.entity() == file", same == file, true)?;

    step(format!(
        "pass a Context where an &mut App is expected, to set the size to {n}"
    ));
    fn resize(cx: &mut App, file: &Entity<File>, size: i64) {
        file.update(cx, |file, _| file.size = size);
    }
    app.update(|cx| {
        folder.update(cx, |folder, cx| {
            if let Some(file) = &folder.file {
                resize(cx, file, n);
            }
        })
    });
    let size = app.update(|cx| file.read(cx).size);
    expect("file.read(cx).size", size, n)?;

    // Folder and file hold each other. Let go, so neither is leaked.
    app.update(|cx| folder.update(cx, |folder, _| folder.file = None));
    Ok(())
}
