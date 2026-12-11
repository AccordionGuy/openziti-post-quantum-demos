// pqcheck: does a TLS server, such as an OpenZiti controller or router,
// negotiate post-quantum key exchange?
//
// It connects twice to each address: once offering ONLY the X25519MLKEM768
// hybrid, and once offering ONLY classical groups. A handshake that
// completes proves the server accepted what was offered.
//
// Usage: go run ./04-check-your-network host:port [host:port ...]
package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./04-check-your-network host:port [host:port ...]")
		os.Exit(2)
	}

	for _, addr := range os.Args[1:] {
		fmt.Println(addr)
		report("X25519MLKEM768 (post-quantum hybrid)", probe(addr, tls.X25519MLKEM768))
		report("X25519 or P-256 (classical only)    ", probe(addr, tls.X25519, tls.CurveP256))
		fmt.Println()
	}
}

// probe completes a TLS 1.3 handshake offering only the given key-exchange groups.
func probe(addr string, groups ...tls.CurveID) error {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
		MinVersion:       tls.VersionTLS13, // the hybrid only exists in TLS 1.3
		CurvePreferences: groups,
		// This tool checks key exchange only. OpenZiti servers present
		// certificates from the network's own CA, which this machine
		// doesn't trust, so certificate checks are off. Never do this
		// in an application.
		InsecureSkipVerify: true,
	})
	if err != nil {
		return err
	}
	return conn.Close()
}

func report(label string, err error) {
	if err != nil {
		fmt.Printf("  %s  no   (%v)\n", label, err)
		return
	}
	fmt.Printf("  %s  yes\n", label)
}
