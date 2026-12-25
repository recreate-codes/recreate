use gpui::{Context, Div, Render, rgb}; //@24+
use gpui::{Context, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::support::{div, env, open, px, root};

struct View;

impl Render for View {
    fn render(&mut self, _cx: &mut Context<Self>) -> Div { //@24+
    fn render(&mut self, _window: &mut Window, _cx: &mut Context<Self>) -> impl IntoElement { //@real
        let words: String = env("WORDS");
        let words = words.split(' ').map(String::from);
        let boxes = (0..env("BOXES")).map(|_| div("box").size(px(20.0)).bg(rgb(env("BOX"))));
        let mut texts = div("texts").flex_col();
        let mut row = div("row").gap(px(10.0));
        if env("ONE_BY_ONE") {
            for word in words {
                texts = texts.child(word);
            }
            for one in boxes {
                row = row.child(one);
            }
        } else {
            texts = texts.children(words);
            row = row.children(boxes);
        }
        root().bg(rgb(env("BG"))).text_color(rgb(env("FG"))).flex_col().child(texts).child(row)
    }
}

pub fn run() {
    open(View);
}
