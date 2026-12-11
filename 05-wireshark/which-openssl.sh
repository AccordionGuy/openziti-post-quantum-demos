#!/usr/bin/env bash
# Which OpenSSL does this ziti-edge-tunnel use? (Linux only: uses ldd.)
#
# A tunneler gets post-quantum key exchange from OpenSSL 3.5 or later.
# Builds from apt or yum use the operating system's OpenSSL; this
# script shows whether a build does that or includes its own.
#
# Usage: ./05-wireshark/which-openssl.sh [path-to-ziti-edge-tunnel]
set -euo pipefail

bin=${1:-$(command -v ziti-edge-tunnel || true)}
if [[ -z "$bin" || ! -x "$bin" ]]; then
  echo "ziti-edge-tunnel not found. Pass its path as the first argument." >&2
  exit 1
fi

echo "Binary:  $bin"
echo "Version: $("$bin" version 2>/dev/null || echo unknown)"

if ldd "$bin" | grep -E 'libssl|libcrypto'; then
  echo "This build uses the system OpenSSL: $(openssl version)"
  echo "It gets post-quantum key exchange only if that's OpenSSL 3.5 or later."
else
  echo "No shared OpenSSL library: this build carries its own copy."
fi
