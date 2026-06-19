#!/usr/bin/env bash
set -euo pipefail

CHART_PATH="helm/stub-inference-app"
CHART_RELEASE_NAME="stub-inference-app"
NAMESPACE="stub-inference-app"

helm upgrade --install "$CHART_RELEASE_NAME" "$CHART_PATH" --namespace "$NAMESPACE" \
  --create-namespace \
  --values "$CHART_PATH/values.deploy.yaml" \
  --values "$CHART_PATH/values.oom.yaml"

kubectl wait --namespace "$NAMESPACE" --for=condition=available deployment/"$CHART_RELEASE_NAME" --timeout=60s

echo "OOM failure profile applied. Run ./scripts/test.sh to generate load."