package api_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type wireIgnorePlan struct {
	File           string   `json:"file"`
	Pattern        string   `json:"pattern"`
	Already        bool     `json:"already"`
	Hidden         []string `json:"hidden"`
	Count          int      `json:"count"`
	Tracked        []string `json:"tracked"`
	TrackedCount   int      `json:"tracked_count"`
	UntrackCommand string   `json:"untrack_command"`
}

// The plan names what would leave the list, and writes nothing; the route
// after it writes the line once, and the status it answers with no longer
// holds what the line hides.
func TestIgnorePlansThenWritesTheLine(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)
	writeInRepo(t, path, "debug.log", "")
	writeInRepo(t, path, "logs/run.log", "")

	plan := decode[wireIgnorePlan](t,
		postJSON(t, handler, "/api/repos/"+id+"/ignore/plan", `{"pattern":"*.log"}`))
	if plan.File != ".gitignore" || plan.Already || plan.Count != 2 ||
		!slices.Equal(plan.Hidden, []string{"debug.log", "logs/run.log"}) {
		t.Fatalf("plan = %+v", plan)
	}

	response := postJSON(t, handler, "/api/repos/"+id+"/ignore", `{"pattern":"*.log"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
	result := decode[struct {
		Added  bool       `json:"added"`
		Status wireStatus `json:"status"`
	}](t, response)
	if !result.Added {
		t.Error("added = false for a line the file did not hold")
	}
	if got := readInRepo(t, path, ".gitignore"); got != "*.log\n" {
		t.Errorf(".gitignore = %q", got)
	}
	for _, file := range result.Status.Files {
		if file.Path == "debug.log" || file.Path == "logs/run.log" {
			t.Errorf("%s is still listed after being ignored", file.Path)
		}
	}
	result.Status.file(t, ".gitignore")

	again := decode[wireIgnorePlan](t,
		postJSON(t, handler, "/api/repos/"+id+"/ignore/plan", `{"pattern":"*.log"}`))
	if !again.Already || again.Count != 0 {
		t.Errorf("plan after writing = %+v, want already and nothing left to hide", again)
	}
}

func TestIgnoreRefusesAComment(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)

	for _, route := range []string{"/ignore/plan", "/ignore"} {
		response := postJSON(t, handler, "/api/repos/"+id+route, `{"pattern":"# not a pattern"}`)
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", route, response.Code, response.Body)
		}
	}
	if _, err := os.Stat(filepath.Join(path, ".gitignore")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused pattern still wrote .gitignore: %v", err)
	}
}

// a.txt is tracked: the line alone leaves it listed, so the plan names it and
// the command that would change that, and only `untrack` runs it — the file
// staying on disk either way.
func TestIgnoreUntracksATrackedFileOnlyWhenAsked(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)

	plan := decode[wireIgnorePlan](t,
		postJSON(t, handler, "/api/repos/"+id+"/ignore/plan", `{"pattern":"/a.txt"}`))
	if plan.Count != 0 || plan.TrackedCount != 1 || !slices.Equal(plan.Tracked, []string{"a.txt"}) {
		t.Fatalf("plan = %+v", plan)
	}
	if want := "git rm --cached --quiet -- ':(literal)a.txt'"; plan.UntrackCommand != want {
		t.Errorf("UntrackCommand = %q, want %q", plan.UntrackCommand, want)
	}

	response := postJSON(t, handler, "/api/repos/"+id+"/ignore", `{"pattern":"/a.txt","untrack":true}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body)
	}
	result := decode[struct {
		Untracked int        `json:"untracked"`
		Status    wireStatus `json:"status"`
	}](t, response)
	if result.Untracked != 1 {
		t.Errorf("untracked = %d, want 1", result.Untracked)
	}
	if file := result.Status.file(t, "a.txt"); !file.Staged || file.Index != "D" {
		t.Errorf("a.txt after untracking = %+v, want a staged deletion", file)
	}
	if got := readInRepo(t, path, "a.txt"); got != "one\nTWO\nthree\nfour\n" {
		t.Errorf("a.txt on disk = %q, want it left alone", got)
	}
}
