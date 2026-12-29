package escalation

import "testing"

func TestAt(t *testing.T) {
	for _, c := range []struct {
		steps, repeat, run, index int
		ok                        bool
	}{
		{2, 0, 0, 0, true}, {2, 0, 1, 1, true}, {2, 0, 2, 0, false},
		{2, 1, 2, 0, true}, {2, 1, 3, 1, true}, {2, 1, 4, 0, false},
		{0, 9, 0, 0, false},
	} {
		if i, ok := At(c.steps, c.repeat, c.run); i != c.index || ok != c.ok {
			t.Errorf("At(%d,%d,%d) = %d,%v", c.steps, c.repeat, c.run, i, ok)
		}
	}
}

func TestValidate(t *testing.T) {
	ok := Policy{Name: "p", Steps: []Step{{WaitMinutes: 15, Targets: []Target{{Kind: "user", ID: "u"}}}}}
	if err := Validate(ok); err != nil {
		t.Fatal(err)
	}
	for name, p := range map[string]Policy{
		"no name":  {Steps: ok.Steps},
		"no steps": {Name: "p"},
		"repeat":   {Name: "p", Repeat: 10, Steps: ok.Steps},
		"wait":     {Name: "p", Steps: []Step{{WaitMinutes: 0, Targets: ok.Steps[0].Targets}}},
		"empty":    {Name: "p", Steps: []Step{{WaitMinutes: 1}}},
		"address":  {Name: "p", Steps: []Step{{WaitMinutes: 1, Targets: []Target{{Kind: "channel", Provider: "slack"}}}}},
		"extra":    {Name: "p", Steps: []Step{{WaitMinutes: 1, Targets: []Target{{Kind: "channel", Provider: "teams", Address: "x"}}}}},
	} {
		if Validate(p) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
