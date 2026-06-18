#!/usr/bin/env bash
# This script destroys the kind cluster created by the up.sh script.
set -euo pipefail
# Delete the kind cluster
kind delete cluster --name=stub-inference-cluster