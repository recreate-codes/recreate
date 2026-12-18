"""Reference solution for the key-value challenge. Passes all 8 stages.

Used by CI to check the tester. Not shipped to learners.
"""
import argparse
import os
import socket
import threading
import time

store = {}  # key -> (value, expires_at or None)
lock = threading.Lock()
log_file = None


def read_command(f):
    line = f.readline()
    if not line:
        return None
    if not line.startswith(b"*"):
        return line.decode().split()
    args = []
    for _ in range(int(line[1:])):
        size = int(f.readline()[1:])
        args.append(f.read(size + 2)[:-2].decode())
    return args


def bulk(value):
    if value is None:
        return b"$-1\r\n"
    data = value.encode()
    return b"$%d\r\n%s\r\n" % (len(data), data)


def apply_set(args):
    key, value = args[1], args[2]
    expires = None
    if len(args) >= 5 and args[3].upper() == "PX":
        expires = time.monotonic() + int(args[4]) / 1000
    store[key] = (value, expires)


def get(key):
    item = store.get(key)
    if item is None:
        return None
    value, expires = item
    if expires is not None and time.monotonic() >= expires:
        del store[key]
        return None
    return value


def handle(conn):
    f = conn.makefile("rb")
    while True:
        args = read_command(f)
        if not args:
            break
        cmd = args[0].upper()
        if cmd == "PING":
            reply = b"+PONG\r\n"
        elif cmd == "ECHO":
            reply = bulk(args[1])
        elif cmd == "SET":
            with lock:
                apply_set(args)
                if log_file and len(args) == 3:
                    log_file.write(" ".join(a.replace(" ", "\\s") for a in args) + "\n")
                    log_file.flush()
                    os.fsync(log_file.fileno())
            reply = b"+OK\r\n"
        elif cmd == "GET":
            with lock:
                reply = bulk(get(args[1]))
        else:
            reply = b"-ERR unknown command\r\n"
        conn.sendall(reply)
    conn.close()


def main():
    global log_file
    parser = argparse.ArgumentParser()
    parser.add_argument("--dir")
    opts = parser.parse_args()
    if opts.dir:
        path = os.path.join(opts.dir, "kv.log")
        if os.path.exists(path):
            with open(path) as existing:
                for line in existing:
                    parts = [p.replace("\\s", " ") for p in line.split()]
                    apply_set(parts)
        log_file = open(path, "a")

    server = socket.create_server(("0.0.0.0", 6379), reuse_port=True)
    print("listening on 6379")
    while True:
        conn, _ = server.accept()
        threading.Thread(target=handle, args=(conn,), daemon=True).start()


if __name__ == "__main__":
    main()
