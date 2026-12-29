package notify

import (
	"context"
	"strings"
)

var slackGroupURL = "https://slack.com/api/usergroups.users.update"

// SetSlackGroup replaces the members of a user group. The bot needs the
// usergroups:write scope.
func SetSlackGroup(ctx context.Context, token, group string, members []string) error {
	_, _, err := slackCall(ctx, slackGroupURL, token, map[string]any{"usergroup": group, "users": strings.Join(members, ",")})
	return err
}
