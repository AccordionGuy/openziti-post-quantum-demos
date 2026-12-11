// Does a TLS connection really use post-quantum key exchange?
// The server below accepts ONLY the X25519MLKEM768 hybrid, so a
// handshake succeeds only if the client negotiates it.
// Needs Go 1.24 or later.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"log"
	"math/big"
	"time"
)

func main() {
	cert := selfSignedCert()

	try(cert, "Go defaults", &tls.Config{})
	try(cert, "CurvePreferences pinned to P-256", &tls.Config{
		CurvePreferences: []tls.CurveID{tls.CurveP256},
	})
	try(cert, "TLS 1.2 only", &tls.Config{
		MaxVersion: tls.VersionTLS12,
	})
}

func try(cert tls.Certificate, label string, client *tls.Config) {
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates:     []tls.Certificate{cert},
		CurvePreferences: []tls.CurveID{tls.X25519MLKEM768}, // hybrid or nothing
	})
	check(err)
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.(*tls.Conn).Handshake()
	}()

	client.InsecureSkipVerify = true // demo only: self-signed cert
	conn, err := tls.Dial("tcp", ln.Addr().String(), client)
	if err != nil {
		fmt.Printf("%-34s FAILED: %v\n", label, err)
		return
	}
	defer conn.Close()
	fmt.Printf("%-34s OK: negotiated X25519MLKEM768\n", label)
}

func selfSignedCert() tls.Certificate {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	check(err)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
