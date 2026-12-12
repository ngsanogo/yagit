package api_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type wireCleanPlan struct {
	Paths    []string `json:"paths"`
	ID       string   `json:"id"`
	Commands []string `json:"commands"`
}

// TestTheCleanPlanIsWhatTheCleanRuns: the list and the commands the
// confirmation shows are the ones the daemon executes, checked against its own
// log of what ran.
func TestTheCleanPlanIsWhatTheCleanRuns(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)
	writeInRepo(t, path, "loose.txt", "throwaway\n")
	writeInRepo(t, path, "build/out.js", "generated\n")
	writeInRepo(t, path, ".git/info/exclude", "*.log\n")
	writeInRepo(t, path, "debug.log", "ignored\n")

	response := postJSON(t, handler, "/api/repos/"+id+"/clean/plan", `{"ignored":false}`)
	if response.Code != http.StatusOK {
		t.Fatalf("plan: status = %d: %s", response.Code, response.Body)
	}
	plan := decode[wireCleanPlan](t, response)

	if want := []string{"build/", "loose.txt"}; !slices.Equal(plan.Paths, want) {
		t.Errorf("paths = %q, want %q", plan.Paths, want)
	}
	want := []string{"git clean --force -d -- ':(literal)build/' ':(literal)loose.txt'"}
	if !slices.Equal(plan.Commands, want) {
		t.Fatalf("commands = %q, want %q", plan.Commands, want)
	}
	if _, err := os.Stat(filepath.Join(path, "loose.txt")); err != nil {
		t.Fatalf("the plan removed loose.txt: %v", err)
	}

	response = postJSON(t, handler, "/api/repos/"+id+"/clean",
		fmt.Sprintf(`{"ignored":false,"plan":%q}`, plan.ID))
	if response.Code != http.StatusOK {
		t.Fatalf("clean: status = %d: %s", response.Code, response.Body)
	}

	// The answer is the status that followed: the tracked change is all that
	// is left, and the ignored file was not part of it to begin with.
	status := decode[wireStatus](t, response)
	if len(status.Files) != 1 || status.Files[0].Path != "a.txt" {
		t.Errorf("status after the clean = %+v, want only a.txt", status.Files)
	}
	if _, err := os.Stat(filepath.Join(path, "debug.log")); err != nil {
		t.Errorf("an ignored file went without -x: %v", err)
	}

	log := decode[struct {
		Executions []struct {
			Command string `json:"command"`
		} `json:"executions"`
	}](t, get(t, handler, "/api/log"))
	ran := make([]string, 0, len(log.Executions))
	for _, execution := range log.Executions {
		ran = append(ran, execution.Command)
	}
	for _, command := range plan.Commands {
		if !slices.Contains(ran, command) {
			t.Errorf("the plan promised %q, which the daemon never ran: %q", command, ran)
		}
	}
}

func TestTheCleanPlanWithIgnoredFilesAddsX(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)
	writeInRepo(t, path, ".git/info/exclude", "*.log\n")
	writeInRepo(t, path, "debug.log", "ignored\n")

	response := postJSON(t, handler, "/api/repos/"+id+"/clean/plan", `{"ignored":true}`)
	if response.Code != http.StatusOK {
		t.Fatalf("plan: status = %d: %s", response.Code, response.Body)
	}
	plan := decode[wireCleanPlan](t, response)
	if want := []string{"git clean --force -d -x -- ':(literal)debug.log'"}; !slices.Equal(plan.Commands, want) {
		t.Fatalf("commands = %q, want %q", plan.Commands, want)
	}

	response = postJSON(t, handler, "/api/repos/"+id+"/clean",
		fmt.Sprintf(`{"ignored":true,"plan":%q}`, plan.ID))
	if response.Code != http.StatusOK {
		t.Fatalf("clean: status = %d: %s", response.Code, response.Body)
	}
	if _, err := os.Stat(filepath.Join(path, "debug.log")); !os.IsNotExist(err) {
		t.Errorf("debug.log is still there: %v", err)
	}
}

// A file written after the list was read is one nobody approved. The clean
// refuses rather than removing it along with the rest.
func TestTheCleanRefusesAPlanTheWorkTreeHasMovedPast(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)
	writeInRepo(t, path, "loose.txt", "throwaway\n")

	response := postJSON(t, handler, "/api/repos/"+id+"/clean/plan", `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("plan: status = %d: %s", response.Code, response.Body)
	}
	plan := decode[wireCleanPlan](t, response)

	writeInRepo(t, path, "late.txt", "arrived after the plan\n")

	response = postJSON(t, handler, "/api/repos/"+id+"/clean", fmt.Sprintf(`{"plan":%q}`, plan.ID))
	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", response.Code, response.Body)
	}
	for _, kept := range []string{"loose.txt", "late.txt"} {
		if _, err := os.Stat(filepath.Join(path, kept)); err != nil {
			t.Errorf("%s went with a refused clean: %v", kept, err)
		}
	}
}

func TestTheCleanRefusesWhatItCannotLeaseOnAPlan(t *testing.T) {
	t.Parallel()

	handler, id, path := openWorkingRepository(t)
	writeInRepo(t, path, "loose.txt", "throwaway\n")

	cases := map[string]struct {
		body string
		want int
	}{
		// No plan is no list the user was shown.
		"no plan": {`{"ignored":false}`, http.StatusBadRequest},
		// Paths are never taken from the client: a field the daemon does not
		// read is refused rather than ignored.
		"paths":  {`{"plan":"x","paths":["."]}`, http.StatusBadRequest},
		"forged": {`{"plan":"not-the-id"}`, http.StatusConflict},
	}
	for name, test := range cases {
		response := postJSON(t, handler, "/api/repos/"+id+"/clean", test.body)
		if response.Code != test.want {
			t.Errorf("%s: status = %d, want %d: %s", name, response.Code, test.want, response.Body)
		}
	}
	if _, err := os.Stat(filepath.Join(path, "loose.txt")); err != nil {
		t.Errorf("loose.txt went with a refused clean: %v", err)
	}
}

// Nothing to remove is nothing to run: never a `git clean --force -d` with no
// pathspec, which removes everything.
func TestTheCleanOfNothingRunsNothing(t *testing.T) {
	t.Parallel()

	handler, id, _ := openWorkingRepository(t)

	response := postJSON(t, handler, "/api/repos/"+id+"/clean/plan", `{}`)
	if response.Code != http.StatusOK {
		t.Fatalf("plan: status = %d: %s", response.Code, response.Body)
	}
	plan := decode[wireCleanPlan](t, response)
	if plan.Paths == nil || len(plan.Paths) != 0 || plan.Commands == nil || len(plan.Commands) != 0 {
		t.Fatalf("plan of a clean work tree = %+v, want two empty lists", plan)
	}

	response = postJSON(t, handler, "/api/repos/"+id+"/clean", fmt.Sprintf(`{"plan":%q}`, plan.ID))
	if response.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409: %s", response.Code, response.Body)
	}
}
