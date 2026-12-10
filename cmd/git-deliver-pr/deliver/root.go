// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

// Package deliver implements the git-deliver-pr CLI commands and delivery engine.
package deliver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/NobleFactor/devlore-cli/pkg/application"
	"github.com/NobleFactor/devlore-cli/pkg/result"
	"github.com/NobleFactor/devlore-cli/pkg/sink"
	"github.com/NobleFactor/devlore-cli/pkg/status"
)

// Exit codes matching BSD sysexits.h, Declare-BashScript, and devlore-cli.
const (
	ExitOK          = 0  // Success
	ExitError       = 1  // The command ran; the answer is failure
	ExitUsage       = 64 // EX_USAGE: command line usage error
	ExitDataErr     = 65 // EX_DATAERR: data format error
	ExitNoInput     = 66 // EX_NOINPUT: cannot open input
	ExitUnavailable = 69 // EX_UNAVAILABLE: service unavailable or missing dependency
	ExitSoftware    = 70 // EX_SOFTWARE: internal software error
	ExitOSErr       = 71 // EX_OSERR: system error
	ExitOSFile      = 72 // EX_OSFILE: critical operating-system file missing
	ExitCantCreate  = 73 // EX_CANTCREAT: cannot create output file
	ExitIOErr       = 74 // EX_IOERR: input or output error
	ExitTempFail    = 75 // EX_TEMPFAIL: temporary failure; retry
	ExitProtocol    = 76 // EX_PROTOCOL: remote protocol error
	ExitNoPerm      = 77 // EX_NOPERM: permission denied
	ExitConfig      = 78 // EX_CONFIG: configuration error
)

// Version information stamped once via -ldflags into devlore-cli/pkg/application.
var (
	version    = application.Version
	commit     = application.Commit
	buildDate  = application.BuildDate
	channel    = application.Channel
	prerelease = application.IsPrerelease()
)

// region EXPORTED FUNCTIONS

// ExitCode maps err to a BSD sysexits status code, matching devlore-cli/cmd/internal/cli.ExitCode.
//
// Parameters:
//   - err: error returned from command validation or execution.
//
// Returns:
//   - int: process exit code.
func ExitCode(err error) int {

	if err == nil {
		return ExitOK
	}

	var ref *refusalError
	if errors.As(err, &ref) && ref.ExitCode > 0 {
		return ref.ExitCode
	}

	msg := err.Error()
	if strings.Contains(msg, "unknown flag:") ||
		strings.Contains(msg, "unknown shorthand flag:") ||
		strings.Contains(msg, "unknown command") ||
		strings.Contains(msg, "flag needs an argument:") ||
		strings.Contains(msg, "accepts ") ||
		strings.Contains(msg, "requires at least") ||
		strings.Contains(msg, "invalid argument") {
		return ExitUsage
	}

	return ExitError
}

// NewRootCmd constructs the root git-deliver-pr Cobra command with shared devlore output, filter, and narration flags.
//
// Returns:
//   - *cobra.Command: configured root command.
func NewRootCmd() *cobra.Command {

	opts := &rootOptions{
		outputFormat: "json",
	}

	rootCmd := &cobra.Command{
		Use:               "git-deliver-pr",
		Short:             "Publish a pull request from a prepared candidate and finish post-merge delivery",
		Long:              "Publish a pull request from a prepared, target-integrated, staged candidate and external data manifest, and finish post-merge delivery with authoritative CI, timing comments, Schedule bookkeeping, lease-guarded cleanup, and canonical main sync.",
		DisableAutoGenTag: true,
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{
			HiddenDefaultCmd: true,
		},
	}

	rootCmd.PersistentFlags().StringVarP(&opts.outputFormat, "output", "o", "json",
		"Output rendering: json, yaml, table, list, markdown, terminal, csv, value, template=BODY, none")
	rootCmd.PersistentFlags().StringArrayVar(&opts.filters, "filter", nil,
		"Filter expression: field=value (repeatable, AND logic)")
	rootCmd.PersistentFlags().StringVar(&opts.jqExpr, "jq", "",
		"jq expression applied after --filter")
	rootCmd.PersistentFlags().BoolVar(&opts.silent, "silent", false,
		"Suppress status narration on stderr")
	rootCmd.PersistentFlags().BoolVarP(&opts.verbose, "verbose", "v", false,
		"Verbose narration on stderr")

	rootCmd.AddCommand(newPublishCmd(opts))
	rootCmd.AddCommand(newFinishCmd(opts))
	rootCmd.AddCommand(newVersionCmd(opts))
	rootCmd.InitDefaultCompletionCmd()

	return rootCmd
}

// ValidateCommandLine rejects duplicate single-value flags, unknown flags, and invalid subcommand invocations before
// Cobra dispatches, printing refusals to stderr.
//
// Parameters:
//   - root: root Cobra command.
//   - args: command-line arguments excluding argv[0].
//
// Returns:
//   - error: ExitUsage refusal if the command line is invalid.
func ValidateCommandLine(root *cobra.Command, args []string) error {

	if err := rejectDuplicateSingleFlags(args); err != nil {
		reportError(root, err)
		return err
	}

	if len(args) == 0 {
		err := newUsageError("A subcommand ('publish', 'finish', or 'version') is required.")
		reportError(root, err)
		return err
	}

	for _, tok := range args {
		if tok == "-h" || tok == "--help" || tok == "help" {
			return nil
		}
	}

	target, _, err := root.Find(args)
	if err != nil {
		uErr := newUsageError(err.Error())
		reportError(root, uErr)
		return uErr
	}

	if target == root {
		uErr := newUsageError(fmt.Sprintf("Unknown subcommand %q; expected 'publish', 'finish', or 'version'.", args[0]))
		reportError(root, uErr)
		return uErr
	}

	return nil
}

// endregion

// region SUPPORTING TYPES

type rootOptions struct {
	outputFormat string
	filters      []string
	jqExpr       string
	silent       bool
	verbose      bool
}

type versionSummary struct {
	Version    string `json:"version"`
	Commit     string `json:"commit"`
	BuildDate  string `json:"build_date"`
	Channel    string `json:"channel,omitempty"`
	Prerelease bool   `json:"prerelease"`
}

// buildPipeline constructs a devlore result.Pipeline writing to cmd.OutOrStdout().
//
// Parameters:
//   - cmd: executing Cobra command.
//
// Returns:
//   - *result.Pipeline: configured filter + formatter pipeline.
//   - error: refusal if --output, --filter, or --jq is invalid.
func (o *rootOptions) buildPipeline(cmd *cobra.Command) (*result.Pipeline, error) {

	formatter, err := result.FormatterByName(o.outputFormat)
	if err != nil {
		return nil, newUsageError(err.Error())
	}

	filter, err := result.FilterByExprs(o.filters, o.jqExpr)
	if err != nil {
		return nil, newUsageError(err.Error())
	}

	outSink := sink.New(cmd.OutOrStdout())
	return result.NewPipeline(filter, formatter, outSink), nil
}

// narrator constructs a devlore status.Narrator writing to cmd.ErrOrStderr() or sink.Discard() when --silent.
//
// Parameters:
//   - cmd: executing Cobra command.
//
// Returns:
//   - *status.Narrator: configured narrator.
func (o *rootOptions) narrator(cmd *cobra.Command) *status.Narrator {

	if o.silent {
		return status.NewNarrator("git-deliver-pr", sink.Discard())
	}

	return status.NewNarrator("git-deliver-pr", sink.New(cmd.ErrOrStderr()))
}

// endregion

// region HELPER FUNCTIONS

// newFinishCmd constructs the `finish` subcommand.
//
// Parameters:
//   - rootOpts: shared root options.
//
// Returns:
//   - *cobra.Command: configured finish subcommand.
func newFinishCmd(rootOpts *rootOptions) *cobra.Command {

	var (
		prRaw           string
		scheduleProject string
	)

	cmd := &cobra.Command{
		Use:   "finish",
		Short: "Verify merge, record ## Time comment and Schedule rows, clean up branch, and sync main worktree",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {

			narr := rootOpts.narrator(cmd)
			pipeline, err := rootOpts.buildPipeline(cmd)
			if err != nil {
				reportError(cmd, err)
				return err
			}

			if strings.TrimSpace(prRaw) == "" {
				err := newUsageError("finish requires --pr <number>.")
				reportError(cmd, err)
				return err
			}

			prNum, err := parsePositivePrFlag(prRaw)
			if err != nil {
				reportError(cmd, err)
				return err
			}

			origDir, err := os.Getwd()
			if err != nil {
				ref := newRefusal("WorkDirUnavailable", fmt.Sprintf("Cannot read working directory: %v", err))
				reportError(cmd, ref)
				return ref
			}

			deliverer := NewDeliverer(origDir, narr)
			summary, err := deliverer.Finish(context.Background(), FinishOptions{
				PrNumber:               prNum,
				ScheduleProject:        strings.TrimSpace(scheduleProject),
				StateDirectoryOverride: resolveCallerPath(os.Getenv("GIT_DELIVER_PR_STATE_DIR"), origDir),
				InitialWorkDir:         origDir,
			})
			if err != nil {
				reportError(cmd, err)
				return err
			}

			if err := pipeline.Emit(summary); err != nil {
				reportError(cmd, err)
				return err
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&prRaw, "pr", "", "Pull request number to finish (required)")
	cmd.Flags().StringVar(&scheduleProject, "schedule-project", "",
		"Title of the Schedule project that records the issues (default: each issue's one project titled \"Schedule: …\")")
	return cmd
}

// newPublishCmd constructs the `publish` subcommand.
//
// Parameters:
//   - rootOpts: shared root options.
//
// Returns:
//   - *cobra.Command: configured publish subcommand.
func newPublishCmd(rootOpts *rootOptions) *cobra.Command {

	var (
		manifestPath    string
		prRaw           string
		scheduleProject string
	)

	cmd := &cobra.Command{
		Use:   "publish",
		Short: "Verify the staged candidate against the manifest, commit, push, open or verify the PR, and wait for its checks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {

			narr := rootOpts.narrator(cmd)
			pipeline, err := rootOpts.buildPipeline(cmd)
			if err != nil {
				reportError(cmd, err)
				return err
			}

			if strings.TrimSpace(manifestPath) == "" {
				err := newUsageError("publish requires --manifest <delivery.json>.")
				reportError(cmd, err)
				return err
			}

			var explicitPr *int
			if prRaw != "" {
				prNum, parseErr := parsePositivePrFlag(prRaw)
				if parseErr != nil {
					reportError(cmd, parseErr)
					return parseErr
				}
				explicitPr = &prNum
			}

			origDir, err := os.Getwd()
			if err != nil {
				ref := newRefusal("WorkDirUnavailable", fmt.Sprintf("Cannot read working directory: %v", err))
				reportError(cmd, ref)
				return ref
			}

			deliverer := NewDeliverer(origDir, narr)
			summary, err := deliverer.Publish(context.Background(), PublishOptions{
				ManifestPath:           resolveCallerPath(manifestPath, origDir),
				ExplicitPrNumber:       explicitPr,
				ScheduleProject:        strings.TrimSpace(scheduleProject),
				StateDirectoryOverride: resolveCallerPath(os.Getenv("GIT_DELIVER_PR_STATE_DIR"), origDir),
				InitialWorkDir:         origDir,
			})
			if err != nil {
				reportError(cmd, err)
				return err
			}

			if err := pipeline.Emit(summary); err != nil {
				reportError(cmd, err)
				return err
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&manifestPath, "manifest", "", "Path to external data-only delivery manifest (required)")
	cmd.Flags().StringVar(&prRaw, "pr", "", "Explicit open pull request number to update or retry")
	cmd.Flags().StringVar(&scheduleProject, "schedule-project", "",
		"Title of the Schedule project that records the issues (default: each issue's one project titled \"Schedule: …\")")
	return cmd
}

// newVersionCmd constructs the `version` subcommand matching devlore-cli apps.
//
// Parameters:
//   - rootOpts: shared root options.
//
// Returns:
//   - *cobra.Command: configured version subcommand.
func newVersionCmd(rootOpts *rootOptions) *cobra.Command {

	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {

			pipeline, err := rootOpts.buildPipeline(cmd)
			if err != nil {
				reportError(cmd, err)
				return err
			}

			return pipeline.Emit(versionSummary{
				Version:    version,
				Commit:     commit,
				BuildDate:  buildDate,
				Channel:    channel,
				Prerelease: prerelease,
			})
		},
	}
}

// parsePositivePrFlag validates a --pr string as a positive integer.
//
// Parameters:
//   - raw: raw CLI flag value.
//
// Returns:
//   - int: parsed PR number.
//   - error: usage error if invalid.
func parsePositivePrFlag(raw string) (int, error) {

	if !rePositiveInt.MatchString(raw) {
		return 0, newUsageError(fmt.Sprintf("Invalid --pr value %q; expected a positive integer.", raw))
	}

	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, newUsageError(fmt.Sprintf("Invalid --pr value %q; expected a positive integer.", raw))
	}

	return n, nil
}

// rejectDuplicateSingleFlags refuses duplicate --manifest, --pr, or --schedule-project flags.
//
// Parameters:
//   - args: raw argv slice.
//
// Returns:
//   - error: usage error when a single-value flag is supplied more than once.
func rejectDuplicateSingleFlags(args []string) error {

	seen := map[string]bool{}
	singleFlags := []string{"--manifest", "--pr", "--schedule-project"}

	for i := 0; i < len(args); i++ {
		tok := args[i]
		if tok == "--" {
			break
		}

		for _, flagName := range singleFlags {
			if tok == flagName {
				if seen[flagName] {
					return newUsageError(fmt.Sprintf("Duplicate %s option.", flagName))
				}
				seen[flagName] = true
				i++
				break
			}

			if strings.HasPrefix(tok, flagName+"=") {
				if seen[flagName] {
					return newUsageError(fmt.Sprintf("Duplicate %s option.", flagName))
				}
				seen[flagName] = true
				break
			}
		}
	}

	return nil
}

// reportError prints a refusal or error to cmd's stderr using the devlore status narrator format.
//
// Parameters:
//   - cmd: Cobra command providing stderr.
//   - err: error to report.
func reportError(cmd *cobra.Command, err error) {

	narr := status.NewNarrator("git-deliver-pr", sink.New(cmd.ErrOrStderr()))
	narr.Error(err.Error())
}

// endregion
