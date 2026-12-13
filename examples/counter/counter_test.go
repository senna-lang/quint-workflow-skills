package counter

import (
	"encoding/json"
	"io/fs"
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
	want   int
}

func TestReplay(t *testing.T) {
	dir := os.Getenv("QUINT_MBT_KIT_TRACES")
	if dir == "" {
		t.Fatal("QUINT_MBT_KIT_TRACES is unset or empty; run sh examples/counter/check.sh --mbt-kit from the repository root")
	}
	paths, err := fs.Glob(os.DirFS(dir), "*.itf.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("Quint generated no ITF traces")
	}

	completed := os.Getenv("QUINT_MBT_KIT_COMPLETED")
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, path))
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

			for i := range trace.States {
				state := &trace.States[i]
				if len(state.Picks) != 0 || state.Picks == nil {
					t.Fatalf("state %d: expected empty mbt::nondetPicks", i)
				}
				want, err := strconv.Atoi(state.Counter.Value)
				if err != nil {
					t.Fatalf("state %d: invalid ITF counter: %v", i, err)
				}
				state.want = want
				if !(i == 0 && state.Action == "init" || i > 0 && state.Action == "step") {
					t.Fatalf("state %d: unexpected mbt::actionTaken %q", i, state.Action)
				}
			}

			var c counter
			for i, state := range trace.States {
				switch {
				case i == 0:
					c = newCounter()
				case !c.step():
					replayMismatch(t, path, "replay state %d (step): implementation rejected a model step", i)
				}
				if c.value != state.want {
					replayMismatch(t, path, "replay state %d (%s): counter = %d, want %d",
						i, state.Action, c.value, state.want)
				}
			}

			if completed != "" {
				f, err := os.OpenFile(completed, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
				if err != nil {
					t.Fatalf("opening completed-trace report: %v", err)
				}
				_, err = f.WriteString(path + "\n")
				closeErr := f.Close()
				if err != nil {
					t.Errorf("writing completed-trace report: %v", err)
				}
				if closeErr != nil {
					t.Errorf("closing completed-trace report: %v", closeErr)
				}
			}
		})
	}
	t.Logf("replayed %d traces", len(paths))
}

func replayMismatch(t *testing.T, name, format string, args ...interface{}) {
	t.Helper()
	t.Errorf(format, args...)
	if path := os.Getenv("QUINT_MBT_KIT_FAILED"); path != "" {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0600)
		if err != nil {
			t.Fatalf("opening failed-trace report: %v", err)
		}
		_, err = f.WriteString(name + "\n")
		closeErr := f.Close()
		if err != nil {
			t.Errorf("writing failed-trace report: %v", err)
		}
		if closeErr != nil {
			t.Errorf("closing failed-trace report: %v", closeErr)
		}
	}
	t.FailNow()
}
