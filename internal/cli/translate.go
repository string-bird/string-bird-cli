package cli

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/string-bird/string-bird-cli/internal/api"
	"github.com/string-bird/string-bird-cli/internal/config"
)

type translateOptions struct {
	locales []string
	scope   string
	wait    bool
	timeout time.Duration
	json    bool
}

func (a *app) translateCmd() *cobra.Command {
	var opts translateOptions
	cmd := &cobra.Command{
		Use:   "translate",
		Short: "Translate what's missing with AI",
		Long: `Start a translate run: AI translates the strings in the background.
Results are saved awaiting approval (sb approve), and never replace a
person's translation.

Scopes: missing (default) translates keys with no translation yet; outdated
translates again what AI wrote against older base text; needed does both.

With --wait, sb follows the run and exits with 1 if it fails or any string
can't be translated.`,
		Example: `  sb translate --wait
  sb translate --locale de --locale fr --scope needed --wait`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.translate(cmd.Context(), opts)
		},
	}
	f := cmd.Flags()
	f.StringSliceVarP(&opts.locales, "locale", "l", nil, "only these locales (repeatable; default every locale but the base)")
	f.StringVar(&opts.scope, "scope", "", "missing, outdated or needed (default missing)")
	f.BoolVar(&opts.wait, "wait", false, "wait until the run is over")
	f.DurationVar(&opts.timeout, "timeout", 30*time.Minute, "how long --wait waits")
	addJSONFlag(cmd, &opts.json)
	return cmd
}

func (a *app) translate(ctx context.Context, opts translateOptions) error {
	p, err := a.loadProject(ctx, config.Need{})
	if err != nil {
		return err
	}
	run, err := p.client.StartTranslateRun(ctx, api.TranslateRequest{Scope: opts.scope, Locales: opts.locales})
	var apiErr *api.Error
	if errors.As(err, &apiErr) && apiErr.Code == "nothing_to_translate" {
		fmt.Fprintln(a.stderr, "Nothing to translate.")
		return nil
	}
	if err != nil {
		return fmt.Errorf("start translate run: %w", err)
	}
	if !opts.json {
		fmt.Fprintf(a.stdout, "started run %s: %d strings (%s)\n", run.ID, run.Total, strings.Join(run.Locales, ", "))
	}
	if !opts.wait {
		if opts.json {
			return printJSON(a.stdout, run)
		}
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, opts.timeout)
	defer cancel()
	lastDone := -1
	for !run.Finished() {
		if err := a.wait(ctx, pollInterval); err != nil {
			return fmt.Errorf("run %s not finished after %s: %w", run.ID, opts.timeout, err)
		}
		if run, err = p.client.TranslateRun(ctx, run.ID); err != nil {
			return fmt.Errorf("check run: %w", err)
		}
		if !opts.json && run.Done+run.Failed != lastDone && !run.Finished() {
			lastDone = run.Done + run.Failed
			fmt.Fprintf(a.stderr, "  %d/%d\n", lastDone, run.Total)
		}
	}
	if opts.json {
		if err := printJSON(a.stdout, run); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(a.stdout, "%s: %d translated, %d failed\n", run.Status, run.Done, run.Failed)
		failures := append([]api.RunFailure(nil), run.Failures...)
		sort.Slice(failures, func(i, j int) bool {
			if failures[i].Locale != failures[j].Locale {
				return failures[i].Locale < failures[j].Locale
			}
			return failures[i].Key < failures[j].Key
		})
		for _, f := range failures {
			fmt.Fprintf(a.stdout, "  %s %s: %s\n", f.Locale, f.Key, f.Reason)
		}
		if run.Done > 0 {
			fmt.Fprintf(a.stdout, "Review and approve: sb approve --run %s\n", run.ID)
		}
	}
	switch {
	case run.Status != api.RunCompleted:
		return fmt.Errorf("run %s %s: %s", run.ID, run.Status, orDash(run.Error))
	case run.Failed > 0:
		return fmt.Errorf("run %s: %d strings couldn't be translated", run.ID, run.Failed)
	}
	return nil
}

type approveOptions struct {
	locale string
	run    string
	prefix string
}

func (a *app) approveCmd() *cobra.Command {
	var opts approveOptions
	cmd := &cobra.Command{
		Use:   "approve",
		Short: "Approve translations awaiting approval",
		Long: `Approve what AI translated, so releases include it. Pick translations
awaiting approval by locale, by run (what sb translate wrote), or both;
--prefix narrows either. Outdated ones are skipped: translate them again first.`,
		Example: `  sb approve --run run_01jeg...
  sb approve --locale de --prefix checkout.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.approve(cmd.Context(), opts)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&opts.locale, "locale", "l", "", "approve this locale's translations awaiting approval")
	f.StringVar(&opts.run, "run", "", "approve what this translate run wrote")
	f.StringVar(&opts.prefix, "prefix", "", "only keys starting with this")
	cmd.MarkFlagsOneRequired("locale", "run")
	return cmd
}

func (a *app) approve(ctx context.Context, opts approveOptions) error {
	p, err := a.loadProject(ctx, config.Need{})
	if err != nil {
		return err
	}
	req := api.ApproveRequest{Locale: opts.locale, Prefix: opts.prefix}
	if opts.run != "" {
		run, err := p.client.TranslateRun(ctx, opts.run)
		if err != nil {
			return fmt.Errorf("get run: %w", err)
		}
		if run.RevisionID == nil {
			fmt.Fprintln(a.stdout, "approved 0: the run saved nothing")
			return nil
		}
		req.RevisionID = *run.RevisionID
	}
	res, err := p.client.Approve(ctx, req)
	if err != nil {
		return fmt.Errorf("approve: %w", err)
	}
	fmt.Fprintf(a.stdout, "approved %d", res.Approved)
	if res.SkippedOutdated > 0 {
		fmt.Fprintf(a.stdout, ", skipped %d outdated", res.SkippedOutdated)
	}
	fmt.Fprintln(a.stdout)
	return nil
}
