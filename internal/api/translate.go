package api

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Translate run statuses. Queued and running are in progress.
const (
	RunQueued    = "queued"
	RunRunning   = "running"
	RunCompleted = "completed"
	RunFailed    = "failed"
	RunCancelled = "cancelled"
)

// Run is a translate run: AI translating a set of strings in the background.
type Run struct {
	ID         string                 `json:"id"`
	Status     string                 `json:"status"`
	Scope      string                 `json:"scope"`
	Locales    []string               `json:"locales"`
	Total      int                    `json:"total"`
	Done       int                    `json:"done"`
	Failed     int                    `json:"failed"`
	Progress   map[string]RunProgress `json:"progress"`
	Failures   []RunFailure           `json:"failures"`
	RevisionID *string                `json:"revision_id"`
	Error      string                 `json:"error"`
	CreatedAt  time.Time              `json:"created_at"`
	FinishedAt *time.Time             `json:"finished_at"`
}

// RunProgress counts one locale of a run.
type RunProgress struct {
	Total  int `json:"total"`
	Done   int `json:"done"`
	Failed int `json:"failed"`
}

// RunFailure is a string a run couldn't translate.
type RunFailure struct {
	KeyID  string `json:"key_id"`
	Key    string `json:"key"`
	Locale string `json:"locale"`
	Reason string `json:"reason"`
}

// Finished reports whether the run is over.
func (r Run) Finished() bool {
	return r.Status != RunQueued && r.Status != RunRunning
}

// TranslateRequest starts a run. Scope is missing (default), outdated or
// needed; no locales means every locale but the base.
type TranslateRequest struct {
	Scope   string   `json:"scope,omitempty"`
	Locales []string `json:"locales,omitempty"`
}

// StartTranslateRun starts a translate run in the background.
func (c *Client) StartTranslateRun(ctx context.Context, r TranslateRequest) (Run, error) {
	var out struct {
		Run Run `json:"run"`
	}
	if err := c.doJSON(ctx, http.MethodPost, c.projectPath("/translate-runs", nil), r, &out); err != nil {
		return Run{}, err
	}
	return out.Run, nil
}

// TranslateRun fetches a run.
func (c *Client) TranslateRun(ctx context.Context, id string) (Run, error) {
	var out struct {
		Run Run `json:"run"`
	}
	if err := c.doJSON(ctx, http.MethodGet, c.projectPath("/translate-runs/"+url.PathEscape(id), nil), nil, &out); err != nil {
		return Run{}, err
	}
	return out.Run, nil
}

// ApproveRequest picks the translations awaiting approval to approve; the
// filters combine, and at least one of Locale and RevisionID is needed.
type ApproveRequest struct {
	Locale     string `json:"locale,omitempty"`
	RevisionID string `json:"revision_id,omitempty"`
	Prefix     string `json:"prefix,omitempty"`
}

// ApproveResult counts an approval.
type ApproveResult struct {
	Approved        int     `json:"approved"`
	SkippedOutdated int     `json:"skipped_outdated"`
	RevisionID      *string `json:"revision_id"`
}

// Approve approves translations awaiting approval.
func (c *Client) Approve(ctx context.Context, r ApproveRequest) (ApproveResult, error) {
	var out ApproveResult
	if err := c.doJSON(ctx, http.MethodPost, c.projectPath("/translations/approve", nil), r, &out); err != nil {
		return ApproveResult{}, err
	}
	return out, nil
}
