# The image your code runs in when you type `recreate test`.
FROM rust:1.100-slim
# Build outside the project folder, so the container and your own computer
# don't overwrite each other's files.
ENV CARGO_TARGET_DIR=/tmp/target
WORKDIR /app
