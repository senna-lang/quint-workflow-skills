#!/bin/sh
set -eu

mode=${1-}
case "$#:$mode" in
    0:|1:--mbt-kit) ;;
    *)
        printf 'Usage: %s [--mbt-kit]\n' "$0" >&2
        exit 2
        ;;
esac

if [ -z "$mode" ]; then
    version=$(quint --version)
    if [ "$version" != 0.34.0 ]; then
        printf 'Expected Quint 0.34.0 on PATH, got %s\n' "$version" >&2
        exit 1
    fi
else
    src=$(CDPATH='' cd "$(dirname "$0")" && pwd)
fi

tmp=$(CDPATH='' cd "${TMPDIR:-/tmp}" && pwd)
export TMPDIR="$tmp"
work=$(mktemp -d "$TMPDIR/quint-counter.XXXXXX")
trap 'rm -rf "$work"' 0
trap 'exit 1' HUP INT TERM
cd "$work"

curl -fsSL 'https://raw.githubusercontent.com/quint-co/quint/521099a171a920afa0e6632c5b634afef186944c/quint/testFixture/apalache/tlcCounter.qnt' -o tlcCounter.qnt
if [ -z "$mode" ]; then
    quint verify tlcCounter.qnt --backend tlc --invariants inv </dev/null
    exit $?
fi

cp "$src/counter.go" "$src/counter_test.go" .
set -- go test -v -count=1 -run '^TestReplay$' counter.go counter_test.go
cp "$src/quint-mbt-kit.json" .
if [ -d "$src/regressions" ]; then
    cp -R "$src/regressions" .
fi
npx --yes quint-mbt-kit@0.2.0 run counter --require-completion -- "$@" || {
    status=$?
    trap - 0
    printf 'Preserved counter workspace: %s\n' "$work" >&2
    exit "$status"
}
