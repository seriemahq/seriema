// Package escalation decides who hears about an alert, and when.
package escalation

import (
	"errors"
	"slices"
	"strings"
)

var ErrInvalid = errors.New("invalid policy")

type Target struct {
	Kind     string `json:"kind"`               // schedule, rotation, user or channel
	ID       string `json:"id,omitempty"`       // schedule or user
	Provider string `json:"provider,omitempty"` // channel only
	Address  string `json:"address,omitempty"`  // channel only
}

type Step struct {
	Targets     []Target `json:"targets"`
	WaitMinutes int      `json:"waitMinutes"`
}

type Policy struct {
	ID     string `json:"id"`
	TeamID string `json:"teamId"`
	Name   string `json:"name"`
	Repeat int    `json:"repeat"`
	Steps  []Step `json:"steps"`
}

var (
	addressed = []string{"slack", "telegram", "email"}
	fixed     = []string{"discord", "rocketchat", "teams", "webhook"}
)

func Validate(p Policy) error {
	if strings.TrimSpace(p.Name) == "" || p.Repeat < 0 || p.Repeat > 9 || len(p.Steps) == 0 || len(p.Steps) > 10 {
		return ErrInvalid
	}
	for _, s := range p.Steps {
		if s.WaitMinutes < 1 || s.WaitMinutes > 1440 || len(s.Targets) == 0 || len(s.Targets) > 20 {
			return ErrInvalid
		}
		for _, t := range s.Targets {
			ok := false
			switch t.Kind {
			case "schedule", "user":
				ok = t.ID != ""
			case "rotation":
				id, layer, found := strings.Cut(t.ID, "/")
				ok = found && id != "" && layer != ""
			case "channel":
				ok = slices.Contains(addressed, t.Provider) && t.Address != "" ||
					slices.Contains(fixed, t.Provider) && t.Address == ""
			}
			if !ok {
				return ErrInvalid
			}
		}
	}
	return nil
}

// At returns the step to run after run steps have already run.
func At(steps, repeat, run int) (int, bool) {
	if steps == 0 || run >= steps*(repeat+1) {
		return 0, false
	}
	return run % steps, true
}
