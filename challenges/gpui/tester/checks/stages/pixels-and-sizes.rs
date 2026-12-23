use crate::support::*;

pub fn run() -> Check {
    let (a, b) = (random(1, 499) as f32 + 0.5, random(500, 999) as f32);

    step(format!("px({a}) and px({b})"));
    let (small, big) = (px(a), px(b));
    expect("f32::from(px(a))", f32::from(small), a)?;
    expect("px(a) == px(a)", small == px(a), true)?;
    expect("px(a) == px(b)", small == big, false)?;
    expect("px(a) < px(b)", small < big, true)?;
    expect(
        "Pixels::default() == px(0.)",
        Pixels::default() == px(0.),
        true,
    )?;

    step(format!("size(px({a}), px({b}))"));
    let window: Size<Pixels> = size(small, big);
    let copy = window;
    expect("its width == px(a)", copy.width == small, true)?;
    expect("its height == px(b)", copy.height == big, true)?;
    let turned = window == size(big, small);
    expect("it == size(px(b), px(a))", turned, false)?;
    let empty = Size::<Pixels>::default() == size(px(0.), px(0.));
    expect("Size::default() == size(px(0.), px(0.))", empty, true)?;

    step("size(3, 4), with plain integers");
    let grid: Size<i32> = size(3, 4);
    expect("its width and height", (grid.width, grid.height), (3, 4))
}
