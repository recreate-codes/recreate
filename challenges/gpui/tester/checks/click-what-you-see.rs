use crate::list::List;
use crate::support::{open, say};

pub fn run() {
    open(List::new(|_this, row, _cx| say(format!("clicked row {row}"))));
}
