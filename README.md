# chaostic

A chat room over DNS. Every CHAOS-class TXT lookup posts a message and an empty lookup reads the last 100.

## Usage

```sh
dig @chaos.acid.vegas CH TXT "hello world"   # post a message
dig @chaos.acid.vegas +short CH TXT          # read the last 100 messages
```

- Only printable ASCII is kept, and a message identical to the previous one is ignored.
- Messages live in memory only *(a restart wipes the chat)*.
- Non-CHAOS queries get `REFUSED`.
- History that doesn't fit in UDP is truncated so dig retries over TCP automatically.

## Build

```sh
CGO_ENABLED=0 go build -trimpath -o chaostic .
./chaostic -addr :53
```

A systemd unit is included in `chaostic.service`.
