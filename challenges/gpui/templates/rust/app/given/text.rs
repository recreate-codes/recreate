//! Turns text into pixels, with the font in `fonts/`. It uses the crate
//! `cosmic-text`, as GPUI does on Linux.

use cosmic_text::{Attrs, Buffer, Color, FontSystem, Metrics, Shaping, SwashCache, fontdb};

/// A font that is ready to use. Loading one is slow, so keep it.
pub struct Font {
    fonts: FontSystem,
    letters: SwashCache,
}

/// One line of text, with a place for every letter.
pub struct Line {
    buffer: Buffer,
    /// In pixels.
    pub width: i32,
    pub height: i32,
}

impl Font {
    pub fn load() -> Self {
        let mut fonts = fontdb::Database::new();
        fonts.load_font_data(include_bytes!("../../fonts/IBMPlexSans-Regular.ttf").to_vec());
        Self {
            fonts: FontSystem::new_with_locale_and_db("en-US".into(), fonts),
            letters: SwashCache::new(),
        }
    }

    /// Puts the letters of a text next to each other.
    pub fn line(&mut self, text: &str, size: f32) -> Line {
        let height = (size * 1.618).round();
        let mut buffer = Buffer::new(&mut self.fonts, Metrics::new(size, height));
        buffer.set_text(text, &Attrs::new(), Shaping::Advanced, None);
        buffer.shape_until_scroll(&mut self.fonts, false);
        let width = buffer
            .layout_runs()
            .map(|run| run.line_w)
            .fold(0.0, f32::max);
        Line {
            buffer,
            width: width as i32,
            height: height as i32,
        }
    }

    /// Calls `paint(x, y, covered)` for every pixel that a letter touches.
    /// `covered` says how much of that pixel is inside the letter: 0 is
    /// nothing, 255 is all of it.
    pub fn draw(&mut self, line: &Line, mut paint: impl FnMut(i32, i32, u32)) {
        let black = Color::rgb(0, 0, 0);
        line.buffer.clone().draw(
            &mut self.fonts,
            &mut self.letters,
            black,
            |x, y, _, _, color| {
                paint(x, y, color.a() as u32);
            },
        );
    }
}
