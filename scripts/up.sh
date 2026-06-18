#!/usr/bin/env bash
# This script creates a kind cluster and deploys the stub inference application.
set -euo pipefail

IMAGE_REPOSITORY="stub-inference-app"
IMAGE_TAG="latest"
CHART_PATH="helm/stub-inference-app"
CHART_RELEASE_NAME="stub-inference-app"
NAMESPACE="stub-inference-app"

# Build the Docker stub-inference-app image
docker build -t "${IMAGE_REPOSITORY}:${IMAGE_TAG}" -f Dockerfile .

# Create the kind cluster
kind create cluster --config=scripts/configs/kind-cluster-config.yaml

# Install Metrics Server for HPA support
helm upgrade --install metrics-server metrics-server/metrics-server -n kube-system --values ./scripts/configs/metrics-server-args.yaml

# Load the Docker image into the cluster
kind load docker-image "${IMAGE_REPOSITORY}:${IMAGE_TAG}" --name stub-inference-cluster

# Deploy the stub-inference-app using Helm
helm upgrade --install "${CHART_RELEASE_NAME}" "${CHART_PATH}" --namespace "${NAMESPACE}" --create-namespace \
  --set image.repository="${IMAGE_REPOSITORY}" \
  --set image.tag="${IMAGE_TAG}" \
  --set service.type=NodePort \
  --set service.nodePort=30080

echo "Stub inference app deployed successfully! Wait a few seconds for the pod(s) to be ready. You can access it at http://localhost:8080"