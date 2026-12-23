import socket  # noqa: F401  (you'll need this in stage 1)


def main():
    print("Server starting")
    # Stage 1: bind to a port.
    # 1. Create a TCP server socket bound to ("0.0.0.0", 6379)
    # 2. Listen for connections
    # 3. Accept one client
    # 4. Keep the process alive
    #
    # Read the stage on the site, then run `recreate test`.


if __name__ == "__main__":
    main()


def pong(connection):
    connection.sendall(b"+PONG\r\n")
