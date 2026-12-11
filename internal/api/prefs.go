package api

import (
	"errors"
	"net/http"

	"github.com/ngsanogo/yagit/internal/git"
	"github.com/ngsanogo/yagit/internal/repo"
)

// Git preferences that are not about one repository: the committer identity
// and a read-only view of pull.rebase. The allowed root sits beside them —
// it is daemon configuration about the machine, not a repository, and the
// only thing the interface needs before it can name a place to scan or clone
// into. Discovering repositories walks the disk; reading the root does not.

type identityRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// allowedRoot is the directory the daemon was started with, and the only
// place open, clone and init may land. Named for the refusal the user meets
// ("path outside the allowed root"), not for the flag that set it.
//
// Depth and DepthLimit are the discover defaults the daemon owns: the Scan in
// depth box draws them before the first walk answers, for the same reason
// Root is here rather than on a discover.
type allowedRoot struct {
	Root       string `json:"root"`
	Depth      int    `json:"depth"`
	DepthLimit int    `json:"depth_limit"`
}

func (s *Server) handleGetAllowedRoot(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, s.logger, http.StatusOK, allowedRoot{
		Root:       s.registry.Root(),
		Depth:      repo.DefaultDiscoverDepth,
		DepthLimit: repo.MaxDiscoverDepth,
	})
}

func (s *Server) handleGetIdentity(writer http.ResponseWriter, request *http.Request) {
	identity, err := s.runner.ReadIdentity(request.Context())
	if err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	writeJSON(writer, s.logger, http.StatusOK, identity)
}

func (s *Server) handleSetIdentity(writer http.ResponseWriter, request *http.Request) {
	var body identityRequest
	if !decodeBody(writer, s.logger, request, &body, `{"name":"…","email":"…"}`) {
		return
	}
	if err := s.runner.SetIdentity(request.Context(), body.Name, body.Email); err != nil {
		if errors.Is(err, git.ErrBadIdentity) {
			writeError(writer, s.logger, http.StatusBadRequest, err)
			return
		}
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	identity, err := s.runner.ReadIdentity(request.Context())
	if err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	writeJSON(writer, s.logger, http.StatusOK, identity)
}

// The identity of one repository: who its commits are made as, and the
// repository's own override of the global identity above. Read and written in
// the work tree because commits are made there; a bare repository has no
// commit box to show it in.

func (s *Server) handleGetRepositoryIdentity(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}
	s.writeRepositoryIdentity(writer, request, opened.Path)
}

func (s *Server) handleSetRepositoryIdentity(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}
	var body identityRequest
	if !decodeBody(writer, s.logger, request, &body, `{"name":"…","email":"…"}`) {
		return
	}
	if err := s.runner.SetRepositoryIdentity(request.Context(), opened.Path, body.Name, body.Email); err != nil {
		if errors.Is(err, git.ErrBadIdentity) {
			writeError(writer, s.logger, http.StatusBadRequest, err)
			return
		}
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	s.writeRepositoryIdentity(writer, request, opened.Path)
}

func (s *Server) handleClearRepositoryIdentity(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}
	if err := s.runner.ClearRepositoryIdentity(request.Context(), opened.Path); err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	s.writeRepositoryIdentity(writer, request, opened.Path)
}

// writeRepositoryIdentity answers with the identity as it now reads, so a
// change is confirmed by what git says rather than by what was sent.
func (s *Server) writeRepositoryIdentity(writer http.ResponseWriter, request *http.Request, dir string) {
	identity, err := s.runner.ReadRepositoryIdentity(request.Context(), dir)
	if err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	writeJSON(writer, s.logger, http.StatusOK, identity)
}
