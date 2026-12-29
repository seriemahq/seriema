package directory

import (
	"context"
	"errors"
	"github.com/seriemahq/seriema/internal/schedule"
	"slices"
	"strings"
	"time"
)

// OnCall returns who is on duty in a schedule at a given instant.
func (st *Store) OnCall(ctx context.Context, scheduleID string, at time.Time) ([]string, error) {
	// "schedule/layer" asks for one rotation alone.
	scheduleID, layer, rotation := strings.Cut(scheduleID, "/")
	sc, err := st.Schedule(ctx, scheduleID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil // the schedule was deleted after the policy was saved
	}
	if err != nil {
		return nil, err
	}
	members, err := st.ActiveMembers(ctx, sc.TeamID)
	if err != nil {
		return nil, err
	}
	overrides, err := st.Overrides(ctx, sc.ID, at, at.Add(time.Minute))
	if err != nil {
		return nil, err
	}
	if rotation {
		sc.Layers = slices.DeleteFunc(sc.Layers, func(l schedule.Layer) bool { return l.ID != layer })
		sc.Temporaries = nil
		// An extra person added to the schedule is not part of this rotation.
		overrides = slices.DeleteFunc(overrides, func(o Override) bool { return o.Kind == schedule.Add })
	}
	engine, err := sc.Engine(members)
	if err != nil {
		return nil, err
	}
	return engine.OnCall(EngineOverrides(overrides, members), at), nil
}
