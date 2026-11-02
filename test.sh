#!/bin/bash
# Local smoke test: ./test.sh
cd "$(dirname "$0")"
./chaostic -addr 127.0.0.1:5353 &
PID=$!
sleep 1
D="dig @127.0.0.1 -p 5353 +short CH TXT"
for m in "hello world" "hello world" "dots. in msg" $'bad\x01chars' version.bind; do $D "$m"; done
echo "--- history"; $D
echo "--- IN class"; dig @127.0.0.1 -p 5353 IN A example.com | grep status
for i in $(seq 1 120); do $D "msg number $i padded out to make it longer" >/dev/null; done
echo "--- udp no edns"; dig @127.0.0.1 -p 5353 CH TXT +noedns +ignore . | grep -E 'flags:|ANSWER:'
echo "--- auto tcp fallback"; $D | wc -l; $D | head -2
kill $PID
