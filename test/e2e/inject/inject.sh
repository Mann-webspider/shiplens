#!/bin/sh
# Inject one realistic production failure into the test cluster.
#
#   ./inject.sh crashloop        pod crash-loops on a missing env var
#   ./inject.sh oomkill          container exceeds its memory limit
#   ./inject.sh stalled-rollout  new pod is unschedulable, rollout stalls
#   ./inject.sh latency          service starts responding slowly
#   ./inject.sh errors           service starts returning 500s
#   ./inject.sh drift            live state edited outside Git
#   ./inject.sh clean            remove everything injected
#
# These are the development fixtures, the E2E suite, the evaluation method and
# the demo, all at once. CLAUDE.md §7.7.
set -e

NS=shiplens-e2e
CTX=kind-shiplens
DIR=$(dirname "$0")
KUBECTL="kubectl --context $CTX --namespace $NS"

apply() { $KUBECTL apply -f "$DIR/faults/$1"; }

case "${1:-}" in
crashloop)       apply crashloop.yaml ;;
oomkill)         apply oomkill.yaml ;;
stalled-rollout) apply stalled-rollout.yaml ;;
latency)
	apply httpbin.yaml
	$KUBECTL rollout status deployment/httpbin --timeout=120s
	apply load-latency.yaml
	;;
errors)
	apply httpbin.yaml
	$KUBECTL rollout status deployment/httpbin --timeout=120s
	apply load-errors.yaml
	;;
drift)
	# Silent config drift: change live state in a way Git never saw. This is
	# the fault ShipLens must notice without any deploy event to hang it on.
	apply httpbin.yaml
	$KUBECTL patch deployment httpbin --type=json \
		-p='[{"op":"replace","path":"/spec/replicas","value":4}]'
	;;
clean)
	$KUBECTL delete deployment --all --ignore-not-found
	$KUBECTL delete service --all --ignore-not-found
	;;
*)
	sed -n '2,15p' "$0" >&2
	exit 2
	;;
esac

echo "injected: $1"
