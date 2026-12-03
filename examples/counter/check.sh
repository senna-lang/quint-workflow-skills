#!/bin/sh
set -eu

version=$(quint --version)
if [ "$version" != 0.34.0 ]; then
    printf 'Expected Quint 0.34.0 on PATH, got %s\n' "$version" >&2
    exit 1
fi

src=$(CDPATH='' cd "$(dirname "$0")" && pwd)
work=$(mktemp -d "${TMPDIR:-/tmp}/quint-counter.XXXXXX")
trap 'rm -rf "$work"' 0
trap 'exit 1' HUP INT TERM
cd "$work"

curl -fsSL 'https://raw.githubusercontent.com/quint-co/quint/521099a171a920afa0e6632c5b634afef186944c/quint/testFixture/apalache/tlcCounter.qnt' -o tlcCounter.qnt
quint verify tlcCounter.qnt --backend tlc --invariants inv </dev/null
quint run tlcCounter.qnt --backend rust --n-threads 1 --mbt --seed 0x1 \
    --max-samples 2 --n-traces 2 --max-steps 4 --out-itf 'trace_{seq}.itf.json' </dev/null

cp "$src/counter.go" "$src/counter_test.go" .
go test -v -count=1 -run '^TestReplay$' counter.go counter_test.go
