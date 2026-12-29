package directory

import (
	"context"
	"errors"
	"time"
)

// OnCall returns who is on duty in a schedule at a given instant.
func (st *Store) OnCall(ctx context.Context, scheduleID string, at time.Time) ([]string, error) {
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
	engine, err := sc.Engine(members)
	if err != nil {
		return nil, err
	}
	return engine.OnCall(EngineOverrides(overrides, members), at), nil
}
