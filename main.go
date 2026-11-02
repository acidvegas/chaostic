// chaostic - chat over DNS CHAOS TXT records
// Post:  dig @host CH TXT "hello world"
// Read:  dig @host CH TXT
package main

import (
	"flag"
	"log"
	"net"
	"strconv"
	"strings"
	"sync"

	"github.com/miekg/dns"
)

const maxHistory = 100

var (
	mu      sync.Mutex
	history []string
)

// decodeName turns a presentation-format name (with \X and \DDD escapes) back into raw text.
func decodeName(name string) string {
	name = strings.TrimSuffix(name, ".")
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '\\' && i+1 < len(name) {
			if i+3 < len(name) && isDigit(name[i+1]) && isDigit(name[i+2]) && isDigit(name[i+3]) {
				n, _ := strconv.Atoi(name[i+1 : i+4])
				b.WriteByte(byte(n))
				i += 3
			} else {
				b.WriteByte(name[i+1])
				i++
			}
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// sanitize keeps printable ASCII only.
func sanitize(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x20 && s[i] <= 0x7e {
			b.WriteByte(s[i])
		}
	}
	return strings.TrimSpace(b.String())
}

func post(msg string) bool {
	mu.Lock()
	defer mu.Unlock()
	if msg == "" || (len(history) > 0 && history[len(history)-1] == msg) {
		return false
	}
	history = append(history, msg)
	if len(history) > maxHistory {
		history = history[len(history)-maxHistory:]
	}
	return true
}

func txt(name, s string) dns.RR {
	return &dns.TXT{Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeTXT, Class: dns.ClassCHAOS, Ttl: 0}, Txt: []string{s}}
}

func handle(w dns.ResponseWriter, r *dns.Msg) {
	m := new(dns.Msg)
	m.SetReply(r)
	m.Authoritative = true

	// Root accepts any qtype: a bare `dig CH TXT` actually sends `. CH NS`.
	if len(r.Question) != 1 || r.Question[0].Qclass != dns.ClassCHAOS ||
		(r.Question[0].Name != "." && r.Question[0].Qtype != dns.TypeTXT && r.Question[0].Qtype != dns.TypeANY) {
		m.SetRcode(r, dns.RcodeRefused)
		w.WriteMsg(m)
		return
	}

	q := r.Question[0]
	if q.Name == "." {
		mu.Lock()
		for _, h := range history {
			m.Answer = append(m.Answer, txt(q.Name, h))
		}
		mu.Unlock()
	} else if post(sanitize(decodeName(q.Name))) {
		m.Answer = append(m.Answer, txt(q.Name, "ok"))
	} else {
		m.Answer = append(m.Answer, txt(q.Name, "ignored"))
	}

	size := dns.MinMsgSize
	if opt := r.IsEdns0(); opt != nil {
		size = int(opt.UDPSize())
		m.SetEdns0(opt.UDPSize(), false)
	}
	if _, ok := w.RemoteAddr().(*net.UDPAddr); ok {
		m.Truncate(size)
	}
	w.WriteMsg(m)
}

func main() {
	addr := flag.String("addr", ":53", "listen address")
	flag.Parse()

	dns.HandleFunc(".", handle)
	for _, proto := range []string{"udp", "tcp"} {
		srv := &dns.Server{Addr: *addr, Net: proto}
		go func() { log.Fatal(srv.ListenAndServe()) }()
	}
	log.Printf("chaostic listening on %s", *addr)
	select {}
}
