package api_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

type wireCompare struct {
	Head         string `json:"head"`
	AgainstShort string `json:"against_short"`
	Ahead        int    `json:"ahead"`
	Behind       int    `json:"behind"`
	HeadSHA      string `json:"head_sha"`
	AgainstSHA   string `json:"against_sha"`
	AheadCommits []struct {
		Subject string `json:"subject"`
	} `json:"ahead_commits"`
	BehindCommits []struct {
		Subject string `json:"subject"`
	} `json:"behind_commits"`
}

// main holds B, side holds S: one commit each since they parted.
func TestCompareCountsBothSidesOfTheFork(t *testing.T) {
	t.Parallel()

	handler, id, _ := openSwitchableRepository(t)

	response := postJSON(t, handler, "/api/repos/"+id+"/compare", `{"ref":"refs/heads/side"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
	got := decode[wireCompare](t, response)
	if got.Head != "main" || got.AgainstShort != "side" || got.Ahead != 1 || got.Behind != 1 {
		t.Fatalf("compare = %+v, want main 1 ahead of side and 1 behind", got)
	}
	if len(got.AheadCommits) != 1 || got.AheadCommits[0].Subject != "B" ||
		len(got.BehindCommits) != 1 || got.BehindCommits[0].Subject != "S" {
		t.Fatalf("lists = %+v / %+v, want B ahead and S behind", got.AheadCommits, got.BehindCommits)
	}
}

// The diff is asked for by the object names the compare answered with, and
// answers with the commit both sides forked from.
func TestCompareDiffStartsAtTheFork(t *testing.T) {
	t.Parallel()

	handler, id, path := openSwitchableRepository(t)
	compared := decode[wireCompare](t,
		postJSON(t, handler, "/api/repos/"+id+"/compare", `{"ref":"refs/heads/side"}`))

	response := get(t, handler, "/api/repos/"+id+"/compare/diff?from="+
		compared.HeadSHA+"&to="+compared.AgainstSHA)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
	got := decode[struct {
		Base  string            `json:"base"`
		Files []json.RawMessage `json:"files"`
	}](t, response)
	if want := shaOf(t, path, "main~1"); got.Base != want {
		t.Errorf("base = %q, want A, %q", got.Base, want)
	}
	// Every commit in the fixture is empty: no file, and a list rather than
	// null.
	if got.Files == nil || len(got.Files) != 0 {
		t.Errorf("files = %v, want an empty list", got.Files)
	}
}

func TestCompareDiffRefusesWhatIsNotAnObjectName(t *testing.T) {
	t.Parallel()

	handler, id, _ := openSwitchableRepository(t)

	response := get(t, handler, "/api/repos/"+id+"/compare/diff?from=HEAD&to=main")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body)
	}
}

// The repository has a branch and nothing else called side, but a short name
// is still refused: git would resolve it through refs/tags before refs/heads,
// and the answer would count against whichever it found first.
func TestCompareRefusesAShortName(t *testing.T) {
	t.Parallel()

	handler, id, _ := openSwitchableRepository(t)

	response := postJSON(t, handler, "/api/repos/"+id+"/compare", `{"ref":"side"}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body)
	}
}
