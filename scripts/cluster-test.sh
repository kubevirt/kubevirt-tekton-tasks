#!/usr/bin/env bash

set -e

SCRIPT_DIR="$(dirname "$(readlink -f "$0")")"

source "${SCRIPT_DIR}/common.sh"

RET_CODE=0

DEBUG="${DEBUG:-false}"
STORAGE_CLASS="${STORAGE_CLASS:-}"
NUM_NODES="${NUM_NODES:-3}"
ARTIFACT_DIR="${ARTIFACT_DIR:=dist}"
ARTIFACT_DIR="$(readlink -m "${ARTIFACT_DIR}")"
TEST_OUT="${ARTIFACT_DIR}/test.out"

resolve_deploy_namespace

rm -rf "${TEST_OUT}" "${ARTIFACT_DIR}/"junit*
rm -rf "${ARTIFACT_DIR}"

mkdir -p "${ARTIFACT_DIR}"

kubectl get namespaces -o name | grep -Eq "^namespace/$DEPLOY_NAMESPACE$" || kubectl create namespace "$DEPLOY_NAMESPACE" > /dev/null

if [[ "${IS_OKD}" == "true" ]]; then
  # disk-virt pods need fsGroup 107, which pipelines-scc rejects; allow anyuid.
  ANYUID_SUBJECT="system:serviceaccount:${DEPLOY_NAMESPACE}:pipeline"
  trap 'oc adm policy remove-scc-from-user anyuid "${ANYUID_SUBJECT}" > /dev/null 2>&1 || true' EXIT
  kubectl create serviceaccount pipeline -n "${DEPLOY_NAMESPACE}" \
    --dry-run=client -o yaml | kubectl apply -f - > /dev/null
  oc adm policy add-scc-to-user anyuid -z pipeline -n "${DEPLOY_NAMESPACE}"
fi

pushd test || exit
  rm -rf dist
  mkdir dist

  set +ex
  set -o pipefail

  ginkgo -r -p --randomize-all --randomize-suites --fail-on-pending --trace --race --nodes="${NUM_NODES}" -- \
    --deploy-namespace="${DEPLOY_NAMESPACE}" \
    --kubeconfig-path="${KUBECONFIG}" \
    --ginkgo.junit-report="${ARTIFACT_DIR}/xunit_results.xml" \
    --storage-class="${STORAGE_CLASS}" \
    --debug="${DEBUG}" | tee "${TEST_OUT}"

  RET_CODE="${PIPESTATUS[0]}"
  set -e

popd


exit "${RET_CODE}"
