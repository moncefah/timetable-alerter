#!/usr/bin/env bash
set -euo pipefail
nats sub "EDT.events.raw" &
P1=$!
nats sub "EDT.events.diff" &
P2=$!
trap "kill $P1 $P2" EXIT
wait
