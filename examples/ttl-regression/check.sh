#!/bin/sh
set -eu

version=$(quint --version)
if [ "$version" != 0.34.0 ]; then
    printf 'Expected Quint 0.34.0 on PATH, got %s\n' "$version" >&2
    exit 1
fi

src=$(CDPATH='' cd "$(dirname "$0")" && pwd)
work=$(CDPATH='' cd "${TMPDIR:-/tmp}" && mktemp -d "$PWD/quint-ttl-regression.XXXXXX")
trap 'rm -rf "$work"' 0
trap 'exit 1' HUP INT TERM
cd "$work"

run_model() {
    FORCE_COLOR=0 quint run "$src/ttl.qnt" --backend typescript \
        --max-samples 1 --max-steps 4 --seed 0x1 --invariants noExpiredHit "$@" </dev/null
}

run_regression() {
    go test -json=false -v -count=1 -run '^TestDoesNotServeAtExpiry$' cache.go cache_test.go
}

quint typecheck "$src/ttl.qnt" </dev/null

printf '\nQuint before fix (expect an invariant violation):\n'
status=0
run_model --main ttlBeforeFix >quint-before.log 2>&1 || status=$?
cat quint-before.log
if [ "$status" -eq 0 ] || ! grep -Fqx 'error: Invariant violated' quint-before.log ||
    ! grep -q '^\[violation\] ' quint-before.log; then
    printf 'Expected ttlBeforeFix to fail with an invariant violation.\n' >&2
    exit 1
fi

printf '\nQuint after fix (expect an expiry miss):\n'
run_model --main ttlAfterFix --observation expiryMiss

cp "$src/cache.go" "$src/cache_test.go" .
printf '\nGo after fix (expect the regression test to pass):\n'
run_regression

printf '\nGo before fix (expect the expiry assertion to fail):\n'
patch -N -p0 cache.go < "$src/testdata/before-fix.patch"
status=0
run_regression >go-before.log 2>&1 || status=$?
cat go-before.log
if [ "$status" -eq 0 ] || ! grep -q '^--- FAIL: TestDoesNotServeAtExpiry ' go-before.log ||
    ! grep -Eq '^[[:blank:]]+(.*/)?cache_test\.go:[0-9]+: at expiry: got a cache hit' go-before.log; then
    printf 'Expected TestDoesNotServeAtExpiry to fail because of a cache hit at expiry.\n' >&2
    exit 1
fi
