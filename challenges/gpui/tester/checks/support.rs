//! What every check uses: the learner's crate, logging, expectations and
//! random values.

use std::{
    cell::{Cell, RefCell},
    fmt::Debug,
    panic::{AssertUnwindSafe, catch_unwind},
    rc::Rc,
};

#[cfg(feature = "real-gpui")]
pub use gpui::prelude::*;
pub use gpui::*;

/// Why a stage failed, or nothing.
pub type Check = std::result::Result<(), String>;

/// Marks a line as the tester's, so it can be told from the learner's output.
pub const MARK: char = '\u{1f}';

/// Logs what the check does next.
pub fn step(text: impl AsRef<str>) {
    println!("{MARK}> {}", text.as_ref());
}

/// Checks one value and logs it.
pub fn expect<T: PartialEq + Debug>(what: &str, got: T, want: T) -> Check {
    if got == want {
        println!("{MARK}< {what}: {got:?}");
        Ok(())
    } else {
        Err(format!("{what}: expected {want:?}, got {got:?}"))
    }
}

/// Checks that `f` panics with a message containing `text`.
pub fn expect_panic(what: &str, text: &str, f: impl FnOnce()) -> Check {
    let hook = std::panic::take_hook();
    std::panic::set_hook(Box::new(|_| {}));
    let result = catch_unwind(AssertUnwindSafe(f));
    std::panic::set_hook(hook);
    let Err(panic) = result else {
        return Err(format!("{what}: expected a panic, but nothing happened"));
    };
    let message = (panic.downcast_ref::<String>().cloned())
        .or_else(|| panic.downcast_ref::<&str>().map(|s| s.to_string()))
        .unwrap_or_default();
    if message.contains(text) {
        println!("{MARK}< {what}: panicked with {message:?}");
        Ok(())
    } else {
        Err(format!(
            "{what}: expected a panic that says {text:?}, got {message:?}"
        ))
    }
}

/// An app to put entities in, on the learner's stand-in platform.
#[cfg(not(feature = "real-gpui"))]
pub fn new_app() -> App {
    App::with_platform(HeadlessPlatform::new())
}

#[cfg(feature = "real-gpui")]
pub fn new_app() -> TestAppContext {
    TestAppContext::single()
}

/// A list the check and its callbacks both write to.
#[derive(Clone, Default)]
pub struct Log(Rc<RefCell<Vec<String>>>);

impl Log {
    pub fn add(&self, line: impl Into<String>) {
        self.0.borrow_mut().push(line.into());
    }
    /// Returns what was logged since the last call.
    pub fn take(&self) -> Vec<String> {
        std::mem::take(&mut *self.0.borrow_mut())
    }
}

/// Adds a line to a log when it is dropped.
pub struct OnDrop(pub Log, pub &'static str);

impl Drop for OnDrop {
    fn drop(&mut self) {
        self.0.add(self.1);
    }
}

pub fn lines<const N: usize>(lines: [&str; N]) -> Vec<String> {
    lines.iter().map(|line| line.to_string()).collect()
}

thread_local!(static SEED: Cell<u64> = Cell::new(
    // The stage number is part of the seed, so stages don't share values.
    number(std::env::var("RECREATE_SEED").ok()) ^ (number(std::env::args().nth(1)) << 48)
));

fn number(text: Option<String>) -> u64 {
    text.and_then(|text| text.parse().ok()).unwrap_or(1)
}

fn next() -> u64 {
    // SplitMix64
    let seed = SEED.get().wrapping_add(0x9e37_79b9_7f4a_7c15);
    SEED.set(seed);
    let mut z = seed;
    z = (z ^ (z >> 30)).wrapping_mul(0xbf58_476d_1ce4_e5b9);
    z = (z ^ (z >> 27)).wrapping_mul(0x94d0_49bb_1331_11eb);
    z ^ (z >> 31)
}

/// A random number from `from` up to and including `to`.
pub fn random(from: i64, to: i64) -> i64 {
    from + (next() % (to - from + 1) as u64) as i64
}

/// A random made-up word.
pub fn word() -> String {
    let syllables = [
        "ba", "ko", "mi", "ru", "te", "lo", "sa", "ne", "du", "fi", "po", "ga",
    ];
    (0..3).map(|_| syllables[random(0, 11) as usize]).collect()
}
