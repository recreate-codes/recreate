# The image your code runs in when you type `recreate test`.
FROM rust:1.100-slim
# Xvfb is a screen that exists only in memory. The rest is what a window needs
# on Linux.
RUN apt-get update && apt-get install -y --no-install-recommends \
    xvfb pkg-config libx11-xcb-dev libxkbcommon-x11-0 libxcursor1 libxi6 \
    && rm -rf /var/lib/apt/lists/*
# Build outside the project folder, so the container and your own computer
# don't overwrite each other's files.
ENV CARGO_TARGET_DIR=/tmp/target
# Compile the crates that Cargo.toml names once, with an empty framework: winit,
# softbuffer, cosmic-text and taffy. Tests run without a network and only compile
# your code.
WORKDIR /deps
COPY . .
RUN mkdir app counter \
    && touch app/lib.rs \
    && echo 'fn main() {}' > counter/main.rs \
    && cargo build --quiet --locked \
    && cargo clean --quiet -p gpui
WORKDIR /app
