package api

import (
	"errors"
	"io/fs"
	"net/http"

	"github.com/ngsanogo/yagit/internal/edit"
	"github.com/ngsanogo/yagit/internal/git"
)

// Ignoring files, over HTTP: a plan that names what the line would hide and
// which tracked files it cannot, then the line written at the end of the
// .gitignore at the top of the work tree, and those files taken out of the
// index when asked. That file is shared through the repository like any other, and
// shows up as a change to commit — which is why it, and not one inside the
// git directory, is where the line goes.

// ignoreFile is where every pattern is written.
const ignoreFile = ".gitignore"

type ignoreRequest struct {
	Pattern string `json:"pattern"`

	// Untrack also takes the tracked files the pattern matches out of the
	// index, leaving them on disk. Without it a tracked file stays listed
	// whatever the line says. Ignored by the plan, which names them either
	// way.
	Untrack bool `json:"untrack"`
}

const ignoreShape = `{"pattern": "…", "untrack": true|false}`

// ignorePlan is what adding the pattern would do, having done none of it.
type ignorePlan struct {
	File    string `json:"file"`
	Pattern string `json:"pattern"`
	// Already says the file holds this exact line, so adding it changes
	// nothing: the files it names are hidden by something else, or by the
	// line itself once the file is saved.
	Already bool `json:"already"`
	git.IgnorePreview

	// UntrackCommand is the exact command untracking would run, empty when
	// the pattern matches no tracked file.
	UntrackCommand string `json:"untrack_command"`
}

func (s *Server) handleIgnorePlan(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}
	var body ignoreRequest
	if !decodeBody(writer, s.logger, request, &body, ignoreShape) {
		return
	}

	preview, err := s.runner.PreviewIgnore(request.Context(), opened.Path, body.Pattern)
	if err != nil {
		writeError(writer, s.logger, statusForIgnoreError(err), err)
		return
	}

	already := false
	current, err := edit.Read(editLocation(opened), ignoreFile)
	switch {
	case err == nil:
		already = edit.HoldsLine(current.Text, body.Pattern)
	case !errors.Is(err, fs.ErrNotExist):
		writeError(writer, s.logger, statusForEditError(err), err)
		return
	}

	plan := ignorePlan{
		File:          ignoreFile,
		Pattern:       body.Pattern,
		Already:       already,
		IgnorePreview: preview,
	}
	if len(preview.AllTracked) > 0 {
		// From the whole list, not the names the plan carries: past the
		// limit the command still covers every file.
		plan.UntrackCommand = git.CommandLine(git.UntrackArgs(preview.AllTracked))
	}
	writeJSON(writer, s.logger, http.StatusOK, plan)
}

// ignoreResult is whether the line was written, how many tracked files left
// the index, and the status after both: the files the line hides leave the
// list, the .gitignore joins it, and an untracked file shows as a staged
// deletion.
type ignoreResult struct {
	Added     bool          `json:"added"`
	Untracked int           `json:"untracked"`
	Status    statusPayload `json:"status"`
}

func (s *Server) handleIgnore(writer http.ResponseWriter, request *http.Request) {
	opened, err := s.workTree(request)
	if err != nil {
		writeError(writer, s.logger, statusForWorkTreeError(err), err)
		return
	}
	var body ignoreRequest
	if !decodeBody(writer, s.logger, request, &body, ignoreShape) {
		return
	}
	if err := git.CheckIgnorePattern(body.Pattern); err != nil {
		writeError(writer, s.logger, http.StatusBadRequest, err)
		return
	}

	// The line first. Should the untracking after it fail, what is left is a
	// line that a second attempt leaves alone and files still tracked; the
	// other order could leave files out of the index with nothing to say
	// they were meant to stay out.
	_, added, err := edit.AppendLine(editLocation(opened), ignoreFile, body.Pattern)
	if err != nil {
		writeError(writer, s.logger, statusForEditError(err), err)
		return
	}

	untracked := 0
	if body.Untrack {
		tracked, err := s.runner.TrackedMatching(request.Context(), opened.Path, body.Pattern)
		if err != nil {
			writeError(writer, s.logger, statusForIgnoreError(err), err)
			return
		}
		if len(tracked) > 0 {
			if err := s.runner.Untrack(request.Context(), opened.Path, tracked); err != nil {
				writeError(writer, s.logger, statusForOperationError(err), err)
				return
			}
			untracked = len(tracked)
		}
	}

	after, err := s.readStatus(request, opened)
	if err != nil {
		writeError(writer, s.logger, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, s.logger, http.StatusOK, ignoreResult{Added: added, Untracked: untracked, Status: after})
}

func statusForIgnoreError(err error) int {
	if errors.Is(err, git.ErrBadIgnorePattern) {
		return http.StatusBadRequest
	}
	return statusForOperationError(err)
}
