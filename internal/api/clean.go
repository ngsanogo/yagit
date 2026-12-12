package api

import (
	"errors"
	"net/http"

	"github.com/ngsanogo/yagit/internal/git"
)

// Cleaning the work tree over HTTP: what `git clean` would remove, then the
// removal, leased on that answer.
//
// The removal takes no paths from the client. It reads the dry run again and
// runs only if git's answer is byte for byte the one the plan fingerprinted, so
// the list the user approved is the list removed, and a request can never
// widen it — to `.`, to a path the plan did not name, or to nothing at all,
// which for `git clean --force -d` means everything.

// errCleanMoved: the work tree changed between the plan and the clean.
var errCleanMoved = errors.New("what git clean would remove has changed since it was listed")

// errNothingToClean: the dry run lists nothing, so there is nothing to run.
var errNothingToClean = errors.New("git clean lists nothing to remove")

type cleanPlanRequest struct {
	// Ignored adds -x: files the ignore rules hide are removed too.
	Ignored bool `json:"ignored"`
}

type cleanRequest struct {
	Ignored bool `json:"ignored"`

	// Plan is the id the plan answered with, sent back unchanged.
	Plan string `json:"plan"`
}

type cleanPlanPayload struct {
	git.CleanPreview

	// Commands are the exact lines the clean would run, in order. Empty when
	// Paths is: there is then nothing the daemon would run.
	Commands []string `json:"commands"`
}

func (s *Server) handlePlanClean(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}

	var body cleanPlanRequest
	if !decodeBody(writer, s.logger, request, &body, `{"ignored": false}`) {
		return
	}

	preview, err := s.runner.PreviewClean(request.Context(), opened.Path, body.Ignored)
	if err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}

	batches := git.CleanBatches(preview.Paths, body.Ignored)
	commands := make([]string, 0, len(batches))
	for _, args := range batches {
		commands = append(commands, git.CommandLine(args))
	}

	writeJSON(writer, s.logger, http.StatusOK, cleanPlanPayload{CleanPreview: preview, Commands: commands})
}

// handleClean removes what the plan listed, and answers with the status that
// followed.
//
// Destructive and unrecoverable, like a discard: nothing it removes was ever
// committed. The interface shows the list and the commands before calling it.
func (s *Server) handleClean(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}

	var body cleanRequest
	if !decodeBody(writer, s.logger, request, &body, `{"ignored": false, "plan": "…"}`) {
		return
	}
	if body.Plan == "" {
		writeError(writer, s.logger, http.StatusBadRequest,
			errors.New("plan is empty; send back the id the clean plan answered with"))
		return
	}

	preview, err := s.runner.PreviewClean(request.Context(), opened.Path, body.Ignored)
	if err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}
	if len(preview.Paths) == 0 {
		writeError(writer, s.logger, http.StatusConflict, errNothingToClean)
		return
	}
	if preview.ID != body.Plan {
		writeError(writer, s.logger, http.StatusConflict, errCleanMoved)
		return
	}

	if err := s.runner.Clean(uninterrupted(request), opened.Path, preview.Paths, body.Ignored); err != nil {
		writeError(writer, s.logger, statusForOperationError(err), err)
		return
	}

	s.answerWithStatus(writer, request, opened)
}
