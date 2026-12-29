package settings

import (
	"context"

	"github.com/seriemahq/seriema/internal/notify"
)

// SlackGroup updates a user group with the configured Slack bot.
func (s *Store) SlackGroup(ctx context.Context, group string, members []string) error {
	_, token, err := s.available(ctx, "slack")
	if err != nil {
		return err
	}
	return notify.SetSlackGroup(ctx, token, group, members)
}
