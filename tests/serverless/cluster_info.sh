#!/usr/bin/env bash

set +o errexit
echo "####################"
echo "kubectl get pods -A"
echo "###################"
kubectl get pods -A

echo "########################"
echo "kubectl get functions -A"
echo "########################"
kubectl get functions -A

echo "########################################################"
echo "kubectl logs -n kyma-system -l app=serverless --tail=-1"
echo "########################################################"
kubectl logs -n kyma-system -l app=serverless --tail=-1


echo "########################################################"
echo "kubectl logs -n kyma-system -l app=serverless-webhook --tail=-1"
echo "########################################################"
kubectl logs -n kyma-system -l app=serverless-webhook --tail=-1


echo "########################################################"
echo "Get logs from all function build jobs and runtime"
echo "########################################################"
ALL_NAMESPACES=$(kubectl get namespace --no-headers -o custom-columns=name:.metadata.name)
# shellcheck disable=SC2206
ALL=($ALL_NAMESPACES)
for NAMESPACE in "${ALL[@]}"
do
  kubectl logs --namespace "${NAMESPACE}" --all-containers  --selector serverless.kyma-project.io/function-name --ignore-errors --prefix=true --tail=-1
done

echo "########################################################"
echo "Describe all function pods (captures image-pull errors, e.g. ImagePullBackOff)"
echo "########################################################"
for NAMESPACE in "${ALL[@]}"
do
  kubectl describe pods --namespace "${NAMESPACE}" --selector serverless.kyma-project.io/function-name
done

echo "########################################################"
echo "Recent warning events (image pull, scheduling, etc.)"
echo "########################################################"
kubectl get events -A --field-selector type=Warning --sort-by=.lastTimestamp
echo ""
set -o errexit
