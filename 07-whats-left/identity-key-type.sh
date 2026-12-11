#!/usr/bin/env bash
# What kind of key does an OpenZiti identity use?
# Identities authenticate with X.509 certificates. Today those use
# classical keys (elliptic curve or RSA), not post-quantum ones.
#
# Usage: ./07-whats-left/identity-key-type.sh <identity.json>
set -euo pipefail

identity=${1:?usage: $0 <identity.json>}

jq -r '.id.cert' "$identity" \
  | sed 's/^pem://' \
  | openssl x509 -noout -text \
  | grep -E 'Public Key Algorithm|Public-Key:|ASN1 OID|NIST CURVE' \
  | sed 's/^ *//'
