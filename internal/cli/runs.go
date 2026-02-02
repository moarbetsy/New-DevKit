package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/moarbetsy/devkit/internal/core"
)

func cmdRuns(args []string) int {
	if len(args) > 0 && args[0] == "show" {
		return cmdRunsShow(args[1:])
	}

	fs := flag.NewFlagSet("runs", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	domain := fs.String("domain", "", "domain filter (machine|repo|rules|governance)")
	repo := fs.String("repo", "", "repo path filter (absolute match; will be abs()'d)")
	limit := fs.Int("limit", 20, "max runs to show")
	jsonMode := fs.Bool("json", false, "emit JSON logs")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	log := core.NewLogger(*jsonMode)

	st, err := core.LoadState()
	if err != nil {
		log.Error("state", err.Error())
		return 1
	}

	absRepo := *repo
	if absRepo != "" {
		absRepo, err = filepath.Abs(absRepo)
		if err != nil {
			log.Error("repo", err.Error())
			return 1
		}
	}

	// Print newest-first
	count := 0
	for i := len(st.Applies) - 1; i >= 0; i-- {
		r := st.Applies[i]
		if *domain != "" && r.Domain != *domain {
			continue
		}
		if absRepo != "" && r.Repo != absRepo {
			continue
		}
		count++
		fmt.Fprintf(os.Stdout, "%s  %s  %s\n", r.ID, r.Domain, strings.TrimSpace(r.Timestamp))
		if r.Repo != "" {
			fmt.Fprintf(os.Stdout, "  repo: %s\n", r.Repo)
		}
		if r.Invocation != "" {
			fmt.Fprintf(os.Stdout, "  cmd:  %s\n", r.Invocation)
		}
		fmt.Fprintf(os.Stdout, "  actions: %d\n\n", len(r.Actions))

		if *limit > 0 && count >= *limit {
			break
		}
	}
	if count == 0 {
		fmt.Fprintln(os.Stdout, "(no runs found)")
	}
	return 0
}

func cmdRunsShow(args []string) int {
	fs := flag.NewFlagSet("runs show", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	runID := fs.String("run", "", "run id to show (required)")
	jsonMode := fs.Bool("json", false, "emit JSON logs")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*runID) == "" {
		fmt.Fprintln(os.Stderr, "runs show: --run is required")
		return 2
	}

	log := core.NewLogger(*jsonMode)
	st, err := core.LoadState()
	if err != nil {
		log.Error("state", err.Error())
		return 1
	}

	for i := len(st.Applies) - 1; i >= 0; i-- {
		r := st.Applies[i]
		if r.ID != *runID {
			continue
		}
		fmt.Fprintf(os.Stdout, "%s  %s  %s\n", r.ID, r.Domain, strings.TrimSpace(r.Timestamp))
		if r.Repo != "" {
			fmt.Fprintf(os.Stdout, "repo: %s\n", r.Repo)
		}
		if r.Invocation != "" {
			fmt.Fprintf(os.Stdout, "cmd:  %s\n", r.Invocation)
		}
		if len(r.Meta) > 0 {
			fmt.Fprintf(os.Stdout, "meta: %v\n", r.Meta)
		}
		fmt.Fprintln(os.Stdout, "\nactions:")
		for _, a := range r.Actions {
			fmt.Fprintf(os.Stdout, "  - %s  %s  %s\n", a.Kind, a.ActionID, a.Target)
			if a.BackupPath != "" {
				fmt.Fprintf(os.Stdout, "      backup: %s\n", a.BackupPath)
			}
			if len(a.Meta) > 0 {
				fmt.Fprintf(os.Stdout, "      meta: %v\n", a.Meta)
			}
		}
		return 0
	}

	log.Error("runs.show", "run id not found")
	return 1
}
