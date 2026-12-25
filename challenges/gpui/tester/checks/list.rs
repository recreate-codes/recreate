//! The list that the apps with a mouse wheel show, between a box at the top and
//! one at the bottom.

use gpui::{Context, Div, Render, rgb}; //@29+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, px, root};

pub struct List {
    rows: Vec<u32>,
    /// What a click on a row does.
    click: fn(&mut List, u32, &mut Context<List>),
}

impl List {
    pub fn new(click: fn(&mut List, u32, &mut Context<List>)) -> Self {
        List { rows: (0..env("ROWS")).collect(), click }
    }

    pub fn remove(&mut self, row: u32) {
        self.rows.retain(|&other| other != row);
    }
}

impl Render for List {
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@29+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        let click = self.click;
        let rows = self.rows.iter().map(|&row| {
            let clicked = cx.listener(move |this: &mut List, cx| click(this, row, cx)); //@29+
            let clicked = cx.listener(move |this: &mut List, _event, _window, cx| click(this, row, cx)); //@real
            // The tester sees in the green part of the color which row it is.
            let color = 0xc8003c + ((row * 8) << 8);
            gpui::div() //@29+
            gpui::div().id(row as usize).flex() //@real
                .on_click(clicked)
                .child(div("color").size(px(env("ROW"))).bg(rgb(color)))
        });
        root()
            .bg(rgb(env("BG")))
            .flex_col()
            .child(div("top").size(px(env("TOP"))).bg(rgb(env("TOP_COLOR"))))
            .child(div("list").flex_1().flex_col().gap(px(8.0)).overflow_y_scroll().children(rows))
            .child(div("bottom").size(px(60.0)).bg(rgb(env("BOTTOM_COLOR"))))
    }
}
