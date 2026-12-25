use crate::list::List;
use crate::support::open;

pub fn run() {
    open(List::new(|_this, _row, _cx| {}));
}
