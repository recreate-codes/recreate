// Reference solution for the key-value challenge. Passes all 8 stages.
// Used by CI to check the tester. Not shipped to learners.
const net = require("node:net");
const fs = require("node:fs");
const path = require("node:path");

const store = new Map(); // key -> { value, expires }
let logFd = null;

function set(args) {
  let expires = null;
  if (args.length >= 5 && args[3].toUpperCase() === "PX") {
    expires = Date.now() + Number(args[4]);
  }
  store.set(args[1], { value: args[2], expires });
}

function get(key) {
  const item = store.get(key);
  if (!item) return null;
  if (item.expires !== null && Date.now() >= item.expires) {
    store.delete(key);
    return null;
  }
  return item.value;
}

function bulk(v) {
  if (v === null) return "$-1\r\n";
  return `$${Buffer.byteLength(v)}\r\n${v}\r\n`;
}

// Parses as many complete RESP arrays as the buffer holds.
function parse(buf) {
  const commands = [];
  let pos = 0;
  outer: while (pos < buf.length) {
    const start = pos;
    let end = buf.indexOf("\r\n", pos);
    if (end < 0) break;
    const count = Number(buf.slice(pos + 1, end).toString());
    pos = end + 2;
    const args = [];
    for (let i = 0; i < count; i++) {
      end = buf.indexOf("\r\n", pos);
      if (end < 0) { pos = start; break outer; }
      const len = Number(buf.slice(pos + 1, end).toString());
      pos = end + 2;
      if (pos + len + 2 > buf.length) { pos = start; break outer; }
      args.push(buf.slice(pos, pos + len).toString());
      pos += len + 2;
    }
    commands.push(args);
  }
  return { commands, rest: buf.slice(pos) };
}

function handle(args) {
  switch (args[0].toUpperCase()) {
    case "PING": return "+PONG\r\n";
    case "ECHO": return bulk(args[1]);
    case "SET":
      set(args);
      if (logFd !== null && args.length === 3) {
        fs.writeSync(logFd, JSON.stringify([args[1], args[2]]) + "\n");
        fs.fsyncSync(logFd);
      }
      return "+OK\r\n";
    case "GET": return bulk(get(args[1]));
    default: return "-ERR unknown command\r\n";
  }
}

const dirIndex = process.argv.indexOf("--dir");
if (dirIndex > 0) {
  const file = path.join(process.argv[dirIndex + 1], "kv.log");
  if (fs.existsSync(file)) {
    for (const line of fs.readFileSync(file, "utf8").split("\n")) {
      if (line) { const [k, v] = JSON.parse(line); set(["SET", k, v]); }
    }
  }
  logFd = fs.openSync(file, "a");
}

net.createServer((socket) => {
  let pending = Buffer.alloc(0);
  socket.on("data", (chunk) => {
    const { commands, rest } = parse(Buffer.concat([pending, chunk]));
    pending = rest;
    for (const args of commands) socket.write(handle(args));
  });
  socket.on("error", () => {});
}).listen(6379, "0.0.0.0", () => console.log("listening on 6379"));
