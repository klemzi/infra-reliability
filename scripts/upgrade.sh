#!/usr/bin/env bash
set -euo pipefail

CHART_PATH="helm/stub-inference-app"
CHART_RELEASE_NAME="stub-inference-app"
NAMESPACE="stub-inference-app"

helm upgrade --install "${CHART_RELEASE_NAME}" "${CHART_PATH}" --namespace "${NAMESPACE}" \
    --values ./helm/stub-inference-app/values.deploy.yaml
