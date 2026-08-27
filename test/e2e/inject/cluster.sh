#!/bin/sh
# Bring the test cluster up or down.
#
#   ./cluster.sh up     create the kind cluster (idempotent)
#   ./cluster.sh down   delete it
set -e

CLUSTER=shiplens
DIR=$(dirname "$0")

case "${1:-up}" in
up)
	if kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; then
		echo "cluster $CLUSTER already exists"
	else
		kind create cluster --config "$DIR/kind-cluster.yaml" --wait 60s
	fi
	kubectl --context "kind-$CLUSTER" create namespace shiplens-e2e \
		--dry-run=client -o yaml | kubectl --context "kind-$CLUSTER" apply -f -
	;;
down)
	kind delete cluster --name "$CLUSTER"
	;;
*)
	echo "usage: $0 [up|down]" >&2
	exit 2
	;;
esac
