#!/bin/sh
# Coverage gates from CLAUDE.md §7.3: 90% for internal/core, 80% overall.
#
# cmd/ and test/ are excluded from the overall figure deliberately. cmd/ is
# wiring that main exercises and unit tests cannot, and test/ is harness code
# whose job is to be run, not covered. Including either would push the gate
# down for reasons unrelated to how well the code is tested.
#
# This builds with -tags integration on purpose: those tests are what cover the
# store, and measuring coverage without them reports a number that is simply
# wrong. Speed belongs to `make test`; correctness belongs here. See
# docs/adr/0001-integration-tests-behind-a-build-tag.md.
set -e

OVERALL_GATE=80.0
CORE_GATE=90.0

pkgs=$(go list ./... | grep -v '/cmd/' | grep -v '/test/')

go test -tags integration -coverprofile=coverage.out $pkgs >/dev/null
go test -tags integration -coverprofile=core.out ./internal/core/... >/dev/null

total() {
	go tool cover -func="$1" | awk '/^total:/ {print substr($3, 1, length($3)-1)}'
}

overall=$(total coverage.out)
core=$(total core.out)

printf 'coverage: overall %s%% (gate %s%%), core %s%% (gate %s%%)\n' \
	"$overall" "$OVERALL_GATE" "$core" "$CORE_GATE"

fail=0
awk -v v="$overall" -v g="$OVERALL_GATE" 'BEGIN { exit !(v < g) }' && {
	echo "FAIL: overall coverage $overall% is below $OVERALL_GATE%"
	fail=1
}
awk -v v="$core" -v g="$CORE_GATE" 'BEGIN { exit !(v < g) }' && {
	echo "FAIL: core coverage $core% is below $CORE_GATE%"
	fail=1
}
exit $fail
