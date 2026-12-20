---
teaser: Read the request, ignore it, and write one fixed reply.
video: 0123456789abcdef0123456789abcdef
---
## The idea

Every connection gets the same answer, so read and write `+PONG\r\n`.

```go
conn.Write([]byte("+PONG\r\n"))
```
