use crate::list::List;
use crate::support::open;

pub fn run() {
    open(List::new(|this, row, cx| {
        this.remove(row);
        cx.notify();
    }));
}
