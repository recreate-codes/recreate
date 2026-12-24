//! What the test apps share. The tester plays the user: it tells an app what to
//! show through environment variables, looks at its window, and reads what the
//! app prints.

use std::str::FromStr;

/// Starts every line that a test app prints itself. Other lines come from the
/// learner's code.
const MARK: &str = "\x1f";

pub fn say(line: impl std::fmt::Display) {
    println!("{MARK}{line}");
}

pub fn env<T: FromStr>(name: &str) -> T {
    let value = std::env::var(name).unwrap_or_default();
    value.parse().unwrap_or_else(|_| panic!("the tester set {name} to {value:?}"))
}
