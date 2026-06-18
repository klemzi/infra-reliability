#!/usr/bin/env bash
# This script creates a kind cluster and deploys the stub inference application on it using Helm.
set -euo pipefail
# Create the kind cluster
kind create cluster --config=scripts/configs/kind-cluster-config.yaml
