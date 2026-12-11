# Your OpenZiti Network Is Already Post-Quantum (Mostly)

In early December 2026, the NSA published an advisory urging an immediate move to post-quantum cryptography, and the rest of the industry followed within days. ([Filippo Valsorda’s take](https://words.filippo.io/nsa-advisory/) is a good place to start.) The worry is simple: someone can record your encrypted traffic today and decrypt it years from now, once they have a big enough quantum computer.

The good news for OpenZiti users is that, as Clint Dovholuk explained in [OpenZiti uses post-quantum ML-KEM by default](https://blog.openziti.io/openziti-ml-kem-by-default), OpenZiti 1.6 and later already negotiate post-quantum key exchange on their TLS connections. Nobody had to write new crypto code: Go 1.24 and OpenSSL 3.5 turned it on by default, and OpenZiti is built on them.

In this exercise, you’ll prove that on your own network instead of taking anyone’s word for it. Along the way, you’ll see how public-key cryptography works, why post-quantum keys are so much bigger, how easy it is to switch post-quantum off by accident, and what in OpenZiti *isn’t* post-quantum yet.

The goals of this exercise are:

- To understand what “post-quantum” protects, and what it doesn’t
- To check your own OpenZiti network, and know what you’re looking at

This exercise should take about 45 minutes, or 20 if you skip the Linux VM in step 6.

---

## Contents

- [What you’ll see](#what-youll-see)
- [Concepts you need](#concepts-you-need)
- [Prerequisites](#prerequisites)
- [Step 1: Get the repo and set up Python](#step-1-get-the-repo-and-set-up-python)
- [Step 2: Put some traffic in a drawer](#step-2-put-some-traffic-in-a-drawer)
- [Step 3: Public-key cryptography on the back of an envelope](#step-3-public-key-cryptography-on-the-back-of-an-envelope)
- [Step 4: See why everything is bigger](#step-4-see-why-everything-is-bigger)
- [Step 5: Check your network](#step-5-check-your-network)
- [Step 6: Watch the handshake in Wireshark](#step-6-watch-the-handshake-in-wireshark)
- [Step 7: Switch it off by accident](#step-7-switch-it-off-by-accident)
- [Step 8: See what isn’t post-quantum yet](#step-8-see-what-isnt-post-quantum-yet)
- [Applying this to your own application](#applying-this-to-your-own-application)
- [Troubleshooting](#troubleshooting)
- [Reset](#reset)
- [Further reading](#further-reading)

---

## What you’ll see

```
                     ┌────────────┐
                     │ controller │
                     └─────▲──────┘
                           │ PQ hybrid
 ┌──────────┐ PQ hybrid ┌──┴─────┐ PQ hybrid ┌────────┐ PQ hybrid ┌─────────┐
 │ your app │◀─────────▶│ router │◀─────────▶│ router │◀─────────▶│ service │
 └────┬─────┘           └────────┘           └────────┘           └────┬────┘
      └─────────── end-to-end encryption: X25519, still classical ─────┘
```

Every TLS connection in an OpenZiti network, between apps, routers and the controller, negotiates a **post-quantum hybrid** key exchange, as long as *both ends* run current software. The end-to-end encryption that OpenZiti adds between two SDKs runs inside those connections, and it’s still classical for now. You’ll see both in this exercise.

---

## Concepts you need

You’ll need eight concepts, each one tied to something you’ll run.

| | |
|---|---|
| **Public-key cryptography** | Every party has a public key it can share with anyone and a private key it never shares. It rests on math that’s easy one way and hard the other way, like multiplying two primes versus factoring their product. You’ll do it with tiny numbers in step 3. |
| **Key exchange** | How two machines that have never met agree on a secret key while someone watches every message. Classical key exchange uses Diffie-Hellman, usually X25519. |
| **Signature** | Proof that a message came from the holder of a particular private key. OpenZiti identities prove who they are with certificates, which are signatures. |
| **Harvest now, decrypt later** | Recording encrypted traffic today to decrypt once a big enough quantum computer exists. It’s why key exchange had to change first. You’ll make a recording in step 2. |
| **ML-KEM** | The NIST-standard post-quantum replacement for Diffie-Hellman (FIPS 203). It’s a *KEM*: only one side makes a key pair, and the other side sends back a ciphertext. You’ll compare the two in step 4. |
| **Hybrid key exchange** | Running classical X25519 and ML-KEM-768 together and combining the results, so an attacker has to break both. Its TLS name is **X25519MLKEM768**. |
| **Key share** | The public key material a TLS client puts in its first message. A hybrid key share is 1,216 bytes instead of 32, which you’ll see in Wireshark in step 6. |
| **The both-ends rule** | A connection is only post-quantum if both ends support the hybrid. Otherwise they quietly fall back to classical. Steps 5 and 6 test this. |

---

## Prerequisites

- **An OpenZiti 2.0 network you can reach.** The Appetizer’s quickstart, a local quickstart, or your own network all work. Note your controller’s client API address and one edge router’s address. In a default quickstart, those are `localhost:1280` and `localhost:3022`.
- **An identity JSON file** for that network, for step 8.
- **A tunneler or SDK app** that can connect to the network, for steps 2 and 6. Ziti Desktop Edge works.
- **Python 3.10 or later.** Tested with Python 3.13.
- **Go 1.24 or later.** Go 1.24 is the release that added ML-KEM. Tested with Go 1.24.7.
- **tcpdump, Wireshark, jq and the `openssl` command.** macOS includes tcpdump and `openssl`; `brew install jq` and `brew install --cask wireshark` cover the rest.
- **Optional, for step 6:** a Linux VM running Ubuntu 24.04 (on a Mac, [Multipass](https://multipass.run) is the quickest way to get one).

The scripts in this repo were tested on Linux, against local TLS servers set up to behave like current and older OpenZiti components.

---

## Step 1: Get the repo and set up Python

```bash
git clone https://github.com/AccordionGuy/openziti-post-quantum-demos.git
cd openziti-post-quantum-demos
python3 -m venv .venv
.venv/bin/pip install -r requirements.txt
```

That installs [pyca/cryptography](https://cryptography.io) 48 or later, the first version with ML-KEM and ML-DSA, and sympy, which step 3 uses to factor numbers.

---

## Step 2: Put some traffic in a drawer

Start recording the traffic between your machine and an edge router:

```bash
sudo ./01-harvest/capture.sh localhost 3022 lo0
```

On a Mac, use `lo0` for a network running on your own machine, or `en0` for a remote one. On Linux, you can leave the interface off.

Now connect your tunneler or SDK app to the network and use a service for a few seconds. Then press **Ctrl-C**. You’ll have a file named something like `drawer-20261209-212928.pcap`.

That file is exactly what a “harvest now, decrypt later” attacker keeps. They can’t read it today. The question this exercise answers is whether they’ll be able to read it in ten years. Keep the file: you’ll open it in step 6.

---

## Step 3: Public-key cryptography on the back of an envelope

Before looking at what’s changing, see how classical public-key crypto works. Run RSA with primes small enough to check by hand:

```bash
.venv/bin/python 02-envelope/toy_rsa.py
```

```
public key:  (n=3233, e=17)
private key: d=2753
encrypt 65 -> 2790, decrypt -> 65
sign 123 -> 2746, verifies: True
```

Anyone can multiply 61 by 53 to get 3233. Going backward, from 3233 to 61 and 53, is the hard part, and the private key is only easy to compute if you know the two primes.

Then run Diffie-Hellman, the key exchange that every TLS connection used until recently:

```bash
.venv/bin/python 02-envelope/toy_dh.py
```

```
Alice sends 8, Bob sends 19
Alice gets 2, Bob gets 2
```

Someone watching sees 8 and 19 go by, but to get the shared secret, 2, they’d need Alice’s or Bob’s secret number.

Finally, watch the gap between “easy one way” and “hard the other way” open up:

```bash
.venv/bin/python 02-envelope/factor_race.py
```

```
 64-bit product (19 digits): multiply  0.4 µs, factor   0.101 s
 96-bit product (29 digits): multiply  0.7 µs, factor   0.172 s
128-bit product (39 digits): multiply  0.4 µs, factor   0.479 s
144-bit product (44 digits): multiply  0.4 µs, factor   4.396 s
```

Your times will differ, and they jump around from run to run, but multiplying stays under a microsecond while factoring keeps getting slower. A real RSA key is 2048 bits.

A large enough quantum computer running Shor’s algorithm would make factoring, and the math behind Diffie-Hellman and elliptic curves, easy. That’s the whole threat.

---

## Step 4: See why everything is bigger

The post-quantum replacements are fast, but they’re big:

```bash
.venv/bin/python 03-sizes/sizes.py
```

```
KEY EXCHANGE          public key   what the other side sends back
X25519 (classical)        32 B         32 B (its own public key)
ML-KEM-768 (PQ)         1184 B       1088 B (a ciphertext)

SIGNATURES            public key   signature
Ed25519 (classical)       32 B         64 B
ML-DSA-65 (PQ)          1952 B       3309 B
```

ML-KEM also works differently from Diffie-Hellman. With Diffie-Hellman, both sides make a key pair. With ML-KEM, only one side does; the other side uses that public key to make a secret and a ciphertext, and sends the ciphertext back:

```bash
.venv/bin/python 03-sizes/kem.py
go run ./03-sizes/kem-go
```

```
X25519 secrets match:     True
ML-KEM-768 secrets match: True
X25519:     public key   32 bytes, shared secrets match: true
ML-KEM-768: public key 1184 bytes, ciphertext 1088 bytes, shared secrets match: true
```

Read `03-sizes/kem.py` to see the difference in the code. That difference is why WireGuard-based products had to design new handshakes, while OpenZiti, which uses TLS, got post-quantum key exchange from a library upgrade.

---

## Step 5: Check your network

`04-check-your-network` connects to each address twice: once offering *only* the X25519MLKEM768 hybrid, and once offering *only* classical key exchange. A handshake that completes proves the server accepted what was offered.

```bash
go run ./04-check-your-network localhost:1280 localhost:3022
```

```
localhost:1280
  X25519MLKEM768 (post-quantum hybrid)  yes
  X25519 or P-256 (classical only)      yes

localhost:3022
  X25519MLKEM768 (post-quantum hybrid)  yes
  X25519 or P-256 (classical only)      yes
```

Two `yes` answers per address is what you want. The first means the server speaks post-quantum. The second means it still falls back to classical for older clients, which is the both-ends rule at work: a current router talking to an old tunneler still connects, just without post-quantum protection.

If the first line says `no` while the second says `yes`, that component was built with an older Go or OpenSSL. Upgrade it to OpenZiti 2.0.

This tool doesn’t log in as an identity, so a router will drop the connection soon after the handshake. That’s fine: the key exchange this tool checks has already finished by then.

If you have OpenSSL 3.5 or later (check with `openssl version`), you can do the same check without Go. If the handshake completes, the server negotiated the hybrid:

```bash
openssl s_client -connect localhost:1280 -groups X25519MLKEM768 -brief </dev/null
```

---

## Step 6: Watch the handshake in Wireshark

Open the file from step 2 in Wireshark, and apply this display filter to find the first message of each TLS handshake:

```
tls.handshake.type == 1
```

Select a packet, then expand **Transport Layer Security → Handshake Protocol: Client Hello → Extension: key_share**. A current client sends two key shares:

- Group 4588 (0x11ec), **X25519MLKEM768**, with 1,216 bytes of key material. Older versions of Wireshark show this as an unknown group.
- Group 29, **x25519**, with 32 bytes, as a fallback for servers that don’t speak post-quantum yet.

On a real network interface, that ClientHello is now too big for one packet, and Wireshark shows it reassembled from two TCP segments. Some firewalls and load balancers that expect the first message in one packet choke on that. On loopback (`lo0`) you won’t see the split, because loopback allows much bigger packets.

### Optional: the both-ends rule in action

OpenZiti’s `ziti-edge-tunnel` gets its post-quantum support from OpenSSL. Builds from [OpenZiti’s GitHub releases](https://github.com/openziti/ziti-tunnel-sdk-c/releases) have it. Builds from apt or yum use the operating system’s OpenSSL, and Ubuntu 22.04 and 24.04, Debian 12 and RHEL 9 ship versions without post-quantum key exchange turned on.

In an Ubuntu 24.04 VM, install `ziti-edge-tunnel` from OpenZiti’s apt repository as [the Linux tunneler docs](https://openziti.io/docs/reference/tunnelers/linux/) describe, and download the GitHub release build too. Then check which OpenSSL each one uses:

```bash
./05-wireshark/which-openssl.sh /usr/bin/ziti-edge-tunnel
./05-wireshark/which-openssl.sh ./ziti-edge-tunnel
```

Capture each one connecting to your network, and compare their ClientHellos. The apt build’s key_share has only x25519. Same OpenZiti version, same network, no post-quantum protection.

---

## Step 7: Switch it off by accident

Post-quantum key exchange is on by default, which also means it’s easy to switch off without noticing. `06-opt-out` starts a server that accepts *only* the hybrid, then connects to it three ways:

```bash
go run ./06-opt-out
```

```
Go defaults                        OK: negotiated X25519MLKEM768
CurvePreferences pinned to P-256   FAILED: remote error: tls: handshake failure
TLS 1.2 only                       FAILED: remote error: tls: handshake failure
```

In Go, setting `tls.Config.CurvePreferences` to anything that doesn’t include `tls.X25519MLKEM768` opts you out. And the hybrid only exists in TLS 1.3, so a TLS 1.2 connection is classical no matter what.

Against a server that still allows classical key exchange, those two clients wouldn’t fail. They’d connect quietly without post-quantum protection, which is worse. So search your own code:

```bash
grep -rn CurvePreferences --include='*.go' .
```

Run in this repo, that finds the demos in `04-check-your-network` and `06-opt-out`, which set it on purpose.

The same setting goes by other names elsewhere: OpenSSL group lists, nginx’s `ssl_ecdh_curve`, Java’s `jdk.tls.namedGroups`, and Node.js’s `ecdhCurve`.

Try it on OpenZiti itself:

```bash
git clone --depth 1 https://github.com/openziti/ziti.git /tmp/ziti
grep -rn CurvePreferences --include='*.go' /tmp/ziti
```

You should find one hit, pinning P-256, in `controller/rest_server/server.go`. That file is generated by go-swagger from an old template, and its server is never started: the controller only reads the API spec embedded in that package. The controller’s real listeners get their TLS settings from [openziti/identity](https://github.com/openziti/identity), which leaves `CurvePreferences` unset. That’s the kind of thing a quick grep turns up, and why it’s worth knowing which hits matter.

---

## Step 8: See what isn’t post-quantum yet

Post-quantum key exchange protects confidentiality. Three things in OpenZiti aren’t post-quantum yet.

**1. Identities still use classical keys.** OpenZiti identities authenticate with X.509 certificates. See what kind of key yours uses:

```bash
./07-whats-left/identity-key-type.sh my-identity.json
```

```
Public Key Algorithm: id-ecPublicKey
Public-Key: (256 bit)
ASN1 OID: prime256v1
NIST CURVE: P-256
```

You’ll see P-256 or P-384, depending on which SDK enrolled the identity, or RSA if your PKI uses it. Breaking a signature algorithm doesn’t expose recorded traffic, but it would let someone impersonate an identity. Post-quantum certificates (ML-DSA) are the harder half of the industry’s migration, for every vendor.

**2. End-to-end encryption between SDKs is still classical.** When two SDKs talk through OpenZiti, they add their own encryption layer on top of the TLS hops, using X25519 key exchange. Someone recording on the wire only sees post-quantum TLS, but the routers in between see the classical inner layer. Moving that layer to TLS 1.3 is in progress; [Clint’s post](https://blog.openziti.io/openziti-ml-kem-by-default) links the work.

**3. Distro packages.** As step 6 showed, a tunneler that uses an older system OpenSSL falls back to classical.

---

## Applying this to your own application

The same checklist works for anything that uses TLS:

1. **Use TLS 1.3.** The hybrid key exchange doesn’t exist in TLS 1.2.
2. **Don’t pin key-exchange settings** unless you include the hybrid. Step 7 shows how to find them.
3. **Keep runtimes current.** Go 1.24+, OpenSSL 3.5+, JDK 27+, current Node.js, and iOS and macOS 26 all negotiate the hybrid by default.
4. **Check both ends.** Use `04-check-your-network` on your own servers.
5. **Make room for bigger keys.** Fixed-size buffers, database columns and packet-size assumptions that fit 32-byte keys won’t fit 1,184-byte ones.

---

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `go run` fails with `undefined: mlkem` or `undefined: tls.X25519MLKEM768` | Go is older than 1.24 | Install Go 1.24 or later |
| `ImportError: cannot import name 'mlkem'` | pyca/cryptography is older than 48 | `.venv/bin/pip install -r requirements.txt` |
| `04-check-your-network` says `connection refused` on both lines | Wrong address or port | Check your controller’s client API address and the router’s edge listener address |
| The hybrid line says `no` and the classical line says `yes` | That component was built with Go before 1.24 or OpenSSL before 3.5 | Upgrade to OpenZiti 2.0 |
| Both lines say `no` with `protocol version not supported` | The server only speaks TLS 1.2 | It isn’t an OpenZiti controller or router; check the address |
| `capture.sh` fails with a permissions error | tcpdump needs root | Run it with `sudo` |
| `capture.sh` fails with an interface error | Your system doesn’t support the `any` interface | Pass an interface as the third argument: `lo0` or `en0` on a Mac |
| The ClientHello isn’t split across two segments | You captured on loopback | Capture on a real network interface |
| Wireshark shows group 4588 as unknown | Older Wireshark | It’s X25519MLKEM768; upgrade Wireshark to see the name |
| `identity-key-type.sh` prints nothing or a `jq` error | The identity isn’t a JSON file, or is stored in a key store | Use an enrolled identity’s JSON file |

---

## Reset

```bash
rm -f drawer-*.pcap
rm -rf .venv /tmp/ziti
```

Nothing in this exercise changes your OpenZiti network.

---

## Further reading

- [OpenZiti uses post-quantum ML-KEM by default](https://blog.openziti.io/openziti-ml-kem-by-default), Clint Dovholuk, on the OpenZiti tech blog
- [What to Make of the NSA Advisory](https://words.filippo.io/nsa-advisory/), Filippo Valsorda
- [FIPS 203: ML-KEM](https://csrc.nist.gov/pubs/fips/203/final), NIST
- [Shipping post-quantum cryptography to Python](https://blog.trailofbits.com/2026/06/30/shipping-post-quantum-cryptography-to-python/), Trail of Bits
