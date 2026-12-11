// Classical Diffie-Hellman vs. a post-quantum KEM, side by side.
// Needs Go 1.24 or later (crypto/mlkem).
package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/mlkem"
	"crypto/rand"
	"fmt"
	"log"
)

func main() {
	// Classical: X25519 Diffie-Hellman.
	// BOTH sides make a key pair and swap public keys.
	alice, err := ecdh.X25519().GenerateKey(rand.Reader)
	check(err)
	bob, err := ecdh.X25519().GenerateKey(rand.Reader)
	check(err)

	aliceSecret, err := alice.ECDH(bob.PublicKey())
	check(err)
	bobSecret, err := bob.ECDH(alice.PublicKey())
	check(err)

	fmt.Printf("X25519:     public key %4d bytes, shared secrets match: %v\n",
		len(alice.PublicKey().Bytes()), bytes.Equal(aliceSecret, bobSecret))

	// Post-quantum: ML-KEM-768.
	// Only ALICE makes a key pair. Bob uses her public key to
	// generate a secret and a ciphertext that only she can open.
	dk, err := mlkem.GenerateKey768() // Alice's private (decapsulation) key
	check(err)
	ekBytes := dk.EncapsulationKey().Bytes() // Alice sends this to Bob

	ek, err := mlkem.NewEncapsulationKey768(ekBytes) // Bob
	check(err)
	bobSecret, ciphertext := ek.Encapsulate() // Bob keeps the secret, sends the ciphertext

	aliceSecret, err = dk.Decapsulate(ciphertext) // Alice recovers the same secret
	check(err)

	fmt.Printf("ML-KEM-768: public key %4d bytes, ciphertext %4d bytes, shared secrets match: %v\n",
		len(ekBytes), len(ciphertext), bytes.Equal(aliceSecret, bobSecret))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
