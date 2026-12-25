use gpui::{Context, Div, Entity, Render, rgb}; //@22+
use gpui::{Context, Entity, IntoElement, Render, Window, prelude::*, rgb}; //@real

use crate::counters::{Counter, counters, page};
use crate::support::{create, div, env, open_with, px, say};

struct View {
    left: Entity<Counter>,
    right: Entity<Counter>,
    highest: i32,
}

impl View {
    fn total(&self) -> i32 { //@22+
        self.left.read().count + self.right.read().count //@22+
    } //@22+
    fn total(&self, cx: &gpui::App) -> i32 { //@real
        self.left.read(cx).count + self.right.read(cx).count //@real
    } //@real
}

impl Render for View {
    fn render(&mut self, cx: &mut Context<Self>) -> Div { //@22+
    fn render(&mut self, _window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement { //@real
        say(format!("highest {}", self.highest));
        page(&self.left, &self.right)
            .child(format!("Highest: {}", self.highest))
            .child(
                div("reset")
                    .size(px(60.0))
                    .bg(rgb(env("RESET")))
                    .on_click(cx.listener(|this, cx| { //@22+
                    .on_click(cx.listener(|this, _event, _window, cx| { //@real
                        for counter in [&this.left, &this.right] {
                            counter.update(|counter, cx| { //@22+
                            counter.update(cx, |counter, cx| { //@real
                                counter.count = 0;
                                cx.notify();
                            });
                        }
                        say("reset");
                        cx.notify();
                    })),
            )
    }
}

pub fn run() {
    open_with(|cx| {
        let (left, right) = counters(cx, |this, cx| {
            this.count += 1;
            cx.notify();
        });
        let view = View { left: left.clone(), right: right.clone(), highest: env("HIGHEST") };
        let view = create(cx, view);
        view.update(|_, cx| { //@22+
        view.update(cx, |_, cx| { //@real
            for counter in [&left, &right] {
                cx.observe(counter, |this, cx| { //@22+
                cx.observe(counter, |this, _, cx| { //@real
                    let total = this.total(); //@22+
                    let total = this.total(cx); //@real
                    say(format!("observed {total}"));
                    this.highest = this.highest.max(total);
                    cx.notify();
                }); //@22-27
                }) //@28+
                }) //@real
                .detach(); //@28+
                .detach(); //@real
            }
        });
        view
    });
}
