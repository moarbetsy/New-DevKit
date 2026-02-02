package core

import (
	"errors"
	"fmt"
)

type Engine struct {
	log   *Logger
	state *State
}

func NewEngine(log *Logger, st *State) *Engine {
	return &Engine{log: log, state: st}
}

type Plan struct {
	Domain string
	Actions []Action
	Meta map[string]string
}

type Action interface {
	// ID should be stable-ish for rollback mapping.
	ID() string
	Kind() string
	Target() string

	// Describe is human-readable for plan output.
	Describe() string

	// Check returns whether this action is needed.
	Check() (bool, string, error)

	// Apply applies the action and returns a rollback record.
	Apply() (ActionRecord, error)

	// Rollback reverts the change, if possible.
	Rollback(rec ActionRecord) error
}

func (e *Engine) ApplyPlan(plan Plan) error {
	if plan.Domain == "" {
		return errors.New("plan domain required")
	}
	applyID := NewApplyID(plan.Domain)
	rec := ApplyRecord{
		ID:        applyID,
		Domain:    plan.Domain,
		Timestamp: NowUTC(),
		Actions:   []ActionRecord{},
		Meta:      plan.Meta,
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
		rec.Actions = append(rec.Actions, ar)
	}

	e.state.Applies = append(e.state.Applies, rec)
	return nil
}

func (e *Engine) RollbackLast(domain string) error {
	last := -1
	for i := len(e.state.Applies) - 1; i >= 0; i-- {
		if e.state.Applies[i].Domain == domain {
			last = i
			break
		}
	}
	if last == -1 {
		return fmt.Errorf("no apply record found for domain %q", domain)
	}

	ar := e.state.Applies[last]
	e.log.Warn("rollback.id", fmt.Sprintf("%s (%s)", ar.ID, ar.Domain))

	// rollback in reverse order using registered handlers
	for i := len(ar.Actions) - 1; i >= 0; i-- {
		ra := ar.Actions[i]
		if err := RunRollback(ra); err != nil {
			return fmt.Errorf("rollback %s: %w", ra.ActionID, err)
		}
		e.log.Info("rollback.done", fmt.Sprintf("%s %s", ra.Kind, ra.Target))
	}

	// Remove record
	e.state.Applies = append(e.state.Applies[:last], e.state.Applies[last+1:]...)
	return nil
}

// RollbackRun finds the apply record by ID and rolls it back in reverse order, then removes it from state.
func (e *Engine) RollbackRun(runID string) error {
	idx := -1
	for i, r := range e.state.Applies {
		if r.ID == runID {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("no apply record found for run %q", runID)
	}

	ar := e.state.Applies[idx]
	e.log.Warn("rollback.id", fmt.Sprintf("%s (%s)", ar.ID, ar.Domain))

	for i := len(ar.Actions) - 1; i >= 0; i-- {
		ra := ar.Actions[i]
		if err := RunRollback(ra); err != nil {
			return fmt.Errorf("rollback %s: %w", ra.ActionID, err)
		}
		e.log.Info("rollback.done", fmt.Sprintf("%s %s", ra.Kind, ra.Target))
	}

	e.state.Applies = append(e.state.Applies[:idx], e.state.Applies[idx+1:]...)
	return nil
}
