#!/usr/bin/env bash
# Record traffic to an OpenZiti controller or router into a file.
# This is what "harvest now, decrypt later" looks like: an attacker
# can't read this file today, but can keep it until they can.
#
# Usage: sudo ./01-harvest/capture.sh <host> <port> [interface]
#   interface defaults to "any" (Linux). On a Mac, use lo0 for a
#   network running on your own machine, or en0 for a remote one.
set -euo pipefail

usage="usage: sudo $0 <host> <port> [interface]"
host=${1:?$usage}
port=${2:?$usage}
iface=${3:-any}
out="drawer-$(date +%Y%m%d-%H%M%S).pcap"

echo "Recording traffic to ${host}:${port} on ${iface} into ${out}."
echo "Connect a tunneler or SDK app now, then press Ctrl-C to stop."
tcpdump -i "$iface" -w "$out" host "$host" and port "$port"
