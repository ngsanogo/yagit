package api_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

type wireIdentity struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// The global configuration under a file the test owns: PUT writes there.
// After serverOnRoot, which points it at the null device; git reads the
// variable when each command starts, so the later setting is the one used.
func ownGlobalConfiguration(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
}

func TestAllowedRootIsTheRegistryRoot(t *testing.T) {
	t.Parallel()

	handler, root := serverOnRoot(t)

	read := decode[struct {
		Root       string `json:"root"`
		Depth      int    `json:"depth"`
		DepthLimit int    `json:"depth_limit"`
	}](t, get(t, handler, "/api/prefs/root"))
	if read.Root != root {
		t.Fatalf("root = %q, want %q", read.Root, root)
	}
	if read.Depth != 4 || read.DepthLimit != 8 {
		t.Fatalf("depth = %d, depth_limit = %d, want the discover defaults", read.Depth, read.DepthLimit)
	}
}

func TestIdentityIsWrittenAndReadBack(t *testing.T) {
	handler, _ := serverOnRoot(t)
	ownGlobalConfiguration(t)

	saved := putJSON(t, handler, "/api/prefs/identity",
		`{"name":"Ada Lovelace","email":"ada@example.com"}`)
	if saved.Code != http.StatusOK {
		t.Fatalf("PUT status = %d: %s", saved.Code, saved.Body)
	}

	read := decode[wireIdentity](t, get(t, handler, "/api/prefs/identity"))
	if read.Name != "Ada Lovelace" || read.Email != "ada@example.com" {
		t.Fatalf("identity = %+v, want what was saved", read)
	}
}

func TestIdentityRefusesABlankName(t *testing.T) {
	handler, _ := serverOnRoot(t)
	ownGlobalConfiguration(t)

	response := putJSON(t, handler, "/api/prefs/identity", `{"name":"  ","email":"ada@example.com"}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body)
	}
}

type wirePerson struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// wireRepositoryIdentity is the part of the identity answer these tests
// check: who a commit records, what the repository's user.* says, whether
// it is the repository's own.
type wireRepositoryIdentity struct {
	Author wirePerson `json:"author"`
	Name   string     `json:"name"`
	Email  string     `json:"email"`
	Local  bool       `json:"local"`
}

// One repository's identity wins over the global one there, and clearing it
// falls back to the global one rather than to nobody.
func TestRepositoryIdentityOverridesAndFallsBack(t *testing.T) {
	handler, id, _ := openWorkingRepository(t)
	ownGlobalConfiguration(t)
	if saved := putJSON(t, handler, "/api/prefs/identity",
		`{"name":"Ada Lovelace","email":"ada@example.com"}`); saved.Code != http.StatusOK {
		t.Fatalf("global PUT status = %d: %s", saved.Code, saved.Body)
	}
	route := "/api/repos/" + id + "/identity"

	global := wireRepositoryIdentity{
		Author: wirePerson{Name: "Ada Lovelace", Email: "ada@example.com"},
		Name:   "Ada Lovelace", Email: "ada@example.com",
	}
	if read := decode[wireRepositoryIdentity](t, get(t, handler, route)); read != global {
		t.Fatalf("before = %+v, want %+v", read, global)
	}

	saved := putJSON(t, handler, route, `{"name":"Ada at Work","email":"ada@work.example"}`)
	want := wireRepositoryIdentity{
		Author: wirePerson{Name: "Ada at Work", Email: "ada@work.example"},
		Name:   "Ada at Work", Email: "ada@work.example", Local: true,
	}
	if read := decode[wireRepositoryIdentity](t, saved); read != want {
		t.Errorf("after PUT = %+v, want %+v", read, want)
	}

	if refused := putJSON(t, handler, route, `{"name":"","email":"ada@work.example"}`); refused.Code != http.StatusBadRequest {
		t.Errorf("blank name: status = %d, want 400", refused.Code)
	}

	cleared := execute(handler, authenticated(httptest.NewRequest(http.MethodDelete, route, nil)))
	if read := decode[wireRepositoryIdentity](t, cleared); read != global {
		t.Errorf("after DELETE = %+v, want %+v", read, global)
	}
}
