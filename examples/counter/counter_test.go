package counter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type traceState struct {
	Counter struct {
		Value string `json:"#bigint"`
	} `json:"counter"`
	Action string                     `json:"mbt::actionTaken"`
	Picks  map[string]json.RawMessage `json:"mbt::nondetPicks"`
}

func TestReplay(t *testing.T) {
	paths, err := filepath.Glob("trace_*.itf.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("Quint generated no ITF traces")
	}

	reachedCap := false
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var trace struct {
				States []traceState `json:"states"`
			}
			if err := json.Unmarshal(data, &trace); err != nil {
				t.Fatal(err)
			}
			if len(trace.States) == 0 {
				t.Fatal("ITF trace contains no states")
			}

			var c counter
			for i, state := range trace.States {
				if state.Picks == nil || len(state.Picks) != 0 {
					t.Fatalf("state %d: expected empty mbt::nondetPicks", i)
				}
				want, err := strconv.Atoi(state.Counter.Value)
				if err != nil {
					t.Fatalf("state %d: invalid ITF counter: %v", i, err)
				}
				switch {
				case i == 0 && state.Action == "init":
					c = newCounter()
				case i > 0 && state.Action == "step":
					if !c.step() {
						t.Fatalf("replay state %d (step): implementation rejected a model step", i)
					}
				default:
					t.Fatalf("state %d: unexpected mbt::actionTaken %q", i, state.Action)
				}
				if c.value != want {
					t.Fatalf("replay state %d (%s): counter = %d, want %d", i, state.Action, c.value, want)
				}
				if want == 3 {
					reachedCap = true
				}
			}
		})
	}
	if !reachedCap {
		t.Fatal("no replay reached counter=3")
	}
	t.Logf("replayed %d traces; reached counter=3", len(paths))
}
