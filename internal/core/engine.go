package core

import (
	"errors"
	"fmt"
	"os"
)

type Engine struct {
	log   *Logger
	state *State
}

func NewEngine(log *Logger, st *State) *Engine {
	return &Engine{log: log, state: st}
}

type Plan struct {
	Domain  string
	Actions []Action
	Meta    map[string]string
}

type Action interface {
	ID() string
	Kind() string
	Target() string
	Describe() string
	Check() (bool, string, error)
	Apply() (ActionRecord, error)
	Rollback(rec ActionRecord) error // kept for future richer rollback
}

func (e *Engine) ApplyPlan(plan Plan) error {
	if plan.Domain == "" {
		return errors.New("plan domain required")
	}

	applyID := NewApplyID(plan.Domain)
	rec := ApplyRecord{
		ID:         applyID,
		Domain:     plan.Domain,
		Timestamp:  NowUTC(),
		Invocation: "",
		Repo:       "",
		Actions:    []ActionRecord{},
		Meta:       plan.Meta,
	}

	if plan.Meta != nil {
		if v, ok := plan.Meta["invocation"]; ok {
			rec.Invocation = v
		}
		if v, ok := plan.Meta["repo"]; ok {
			rec.Repo = v
		}
	}

	e.log.Info("apply.id", fmt.Sprintf("%s (%s)", applyID, plan.Domain))

	for _, a := range plan.Actions {
		needed, reason, err := a.Check()
		if err != nil {
			return fmt.Errorf("check %s: %w", a.ID(), err)
		}
		if !needed {
			e.log.Info("skip", fmt.Sprintf("%s: %s", a.Describe(), reason))
			continue
		}
		e.log.Info("do", fmt.Sprintf("%s: %s", a.Describe(), reason))
		ar, err := a.Apply()
		if err != nil {
			return fmt.Errorf("apply %s: %w", a.ID(), err)
		}
		if ar.Domain == "" {
			ar.Domain = plan.Domain
		}
		rec.Actions = append(rec.Actions, ar)
	}

	e.state.Applies = append(e.state.Applies, rec)
	return nil
}

type RollbackQuery struct {
	RunID  string
	Domain string
	Repo   string
	Latest bool
}

func (e *Engine) FindApply(q RollbackQuery) (*ApplyRecord, int, error) {
	if q.RunID == "" && !q.Latest {
		q.Latest = true
	}
	for i := len(e.state.Applies) - 1; i >= 0; i-- {
		r := e.state.Applies[i]
		if q.RunID != "" && r.ID != q.RunID {
			continue
		}
		if q.Domain != "" && r.Domain != q.Domain {
			continue
		}
		if q.Repo != "" && r.Repo != q.Repo {
			continue
		}
		return &e.state.Applies[i], i, nil
	}
	return nil, -1, fmt.Errorf("no apply run matches query (run=%q domain=%q repo=%q)", q.RunID, q.Domain, q.Repo)
}

func (e *Engine) RollbackApply(rec *ApplyRecord) error {
	e.log.Warn("rollback.id", fmt.Sprintf("%s (%s) %s", rec.ID, rec.Domain, rec.Invocation))
	for i := len(rec.Actions) - 1; i >= 0; i-- {
		a := rec.Actions[i]
		switch {
		case a.BackupPath != "":
			e.log.Info("rollback.restore", fmt.Sprintf("%s <- %s", a.Target, a.BackupPath))
			if err := CopyFile(a.BackupPath, a.Target, 0o644); err != nil {
				return fmt.Errorf("restore %s: %w", a.Target, err)
			}
		case a.BeforeHash == "":
			e.log.Info("rollback.remove", a.Target)
			_ = os.Remove(a.Target)
		default:
			e.log.Warn("rollback.skip", fmt.Sprintf("%s (no backup; before_hash=%s)", a.Target, a.BeforeHash))
		}
	}
	return nil
}

func (e *Engine) PruneApply(index int) error {
	if index < 0 || index >= len(e.state.Applies) {
		return fmt.Errorf("invalid apply index: %d", index)
	}
	e.state.Applies = append(e.state.Applies[:index], e.state.Applies[index+1:]...)
	return nil
}

// RollbackLast rolls back the latest apply record matching a domain.
// This is used by legacy --rollback flags on some commands.
func (e *Engine) RollbackLast(domain string) error {
	q := RollbackQuery{Domain: domain, Latest: true}
	rec, idx, err := e.FindApply(q)
	if err != nil {
		return err
	}
	if err := e.RollbackApply(rec); err != nil {
		return err
	}
	return e.PruneApply(idx)
}
