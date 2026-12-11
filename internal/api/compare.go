package api

import (
	"errors"
	"net/http"

	"github.com/ngsanogo/yagit/internal/git"
)

// Comparing HEAD against another reference, over HTTP.
//
// Two readings, not operations. Merge and rebase each have their own plan
// routes; these say how far the two tips have run, which commits each holds,
// and what one of them changed since they forked.

type compareRequest struct {
	// Ref is a full reference name. CheckRefName refuses a short name and
	// anything git would read as revision syntax — see git.Compare.
	Ref string `json:"ref"`
}

// handleCompare answers how far HEAD and the named reference have diverged.
func (s *Server) handleCompare(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.lookupRepo(request)
	if err != nil {
		writeError(writer, s.logger, statusForLookupError(err), err)
		return
	}

	var body compareRequest
	if !decodeBody(writer, s.logger, request, &body, `{"ref": "refs/heads/…"}`) {
		return
	}

	result, err := s.runner.Compare(request.Context(), opened.Path, body.Ref)
	if err != nil {
		if errors.Is(err, git.ErrBadRefName) {
			writeError(writer, s.logger, http.StatusBadRequest, err)
			return
		}
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	writeJSON(writer, s.logger, http.StatusOK, result)
}

// handleCompareDiff answers what `to` changed since it and `from` forked.
//
// Both sides are object names, the ones a compare answered with: the diff then
// describes the same two tips the lists beside it were read from, whatever a
// branch has moved to since.
func (s *Server) handleCompareDiff(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.lookupRepo(request)
	if err != nil {
		writeError(writer, s.logger, statusForLookupError(err), err)
		return
	}

	query := request.URL.Query()
	from, err := checkedSHA(query.Get("from"))
	if err != nil {
		writeError(writer, s.logger, http.StatusBadRequest, err)
		return
	}
	to, err := checkedSHA(query.Get("to"))
	if err != nil {
		writeError(writer, s.logger, http.StatusBadRequest, err)
		return
	}
	whitespace, err := requestedWhitespace(query.Get("whitespace"))
	if err != nil {
		writeError(writer, s.logger, http.StatusBadRequest, err)
		return
	}

	diff, err := s.runner.DiffSinceFork(request.Context(), opened.Path, from, to, whitespace)
	if err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	writeJSON(writer, s.logger, http.StatusOK, diff)
}
