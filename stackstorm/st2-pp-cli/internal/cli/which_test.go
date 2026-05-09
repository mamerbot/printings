package cli

import "testing"

func TestRankWhichMatchesExecutionRun(t *testing.T) {
	got := rankWhich(whichIndex, "run a stackstorm action", 3)
	if len(got) == 0 || got[0].Entry.Command != "executions run" {
		t.Fatalf("top match = %+v, want executions run", got)
	}
}

func TestRankWhichEmptyQueryReturnsIndex(t *testing.T) {
	got := rankWhich(whichIndex, "", 10)
	if len(got) != len(whichIndex) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(whichIndex))
	}
}

func TestRankWhichNoMatchReturnsEmpty(t *testing.T) {
	got := rankWhich(whichIndex, "totally-unrelated", 10)
	if len(got) != 0 {
		t.Fatalf("len(got) = %d, want 0", len(got))
	}
}
