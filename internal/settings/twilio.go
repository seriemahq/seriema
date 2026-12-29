package settings

import "context"

// TwilioToken checks incoming calls and texts. It is empty while Twilio is off.
func (s *Store) TwilioToken(ctx context.Context) (string, error) {
	_, token, err := s.available(ctx, "twilio")
	return token, err
}
