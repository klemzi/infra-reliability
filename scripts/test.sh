#!/usr/bin/env bash
set -euo pipefail

# Number of POST requests to send.
MAX_ITERATIONS=5

for i in $(seq 1 "$MAX_ITERATIONS"); do
  echo -e "\nIteration $i"
  curl -X POST http://localhost:8080/predict &
  sleep 3
done

wait
echo -e "\nLoad generation complete!\n"
