// Package api exposes the REST API and enforces permissions.
package api

import (
	"github.com/seriemahq/seriema/internal/ack"
	"github.com/seriemahq/seriema/internal/contact"
	"github.com/seriemahq/seriema/internal/dispatch"
	"github.com/seriemahq/seriema/internal/escalation"
	"github.com/seriemahq/seriema/internal/handover"
	"github.com/seriemahq/seriema/internal/outbox"
	"net/http"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/alert"
	"github.com/seriemahq/seriema/internal/auth"
	"github.com/seriemahq/seriema/internal/catalog"
	"github.com/seriemahq/seriema/internal/chat"
	"github.com/seriemahq/seriema/internal/directory"
	"github.com/seriemahq/seriema/internal/i18n"
	"github.com/seriemahq/seriema/internal/limits"
	"github.com/seriemahq/seriema/internal/organize"
	"github.com/seriemahq/seriema/internal/settings"
)

const cookieName = "seriema_session"

type Deps struct {
	Store           *directory.Store
	Sessions        *auth.Sessions
	Limiter         *auth.Limiter
	Catalog         *i18n.Catalog
	DefaultLanguage string
	SecureCookies   bool
	Settings        *settings.Store
	Services        *catalog.Store
	Alerts          *alert.Store
	IngestLimiter   *auth.Limiter
	CodeLimiter     *auth.Limiter
	Contacts        *contact.Store
	Policies        *escalation.Store
	Queue           *outbox.Store
	Links           *ack.Signer
	Dispatch        *dispatch.Dispatcher
	Actions         *chat.Actions
	Handover        *handover.Store
	Organize        *organize.Store
	Version         string
	Pool            limits.Querier // for limits checked at the edge
}

type server struct{ Deps }

type handler func(w http.ResponseWriter, r *http.Request) error

type userHandler func(w http.ResponseWriter, r *http.Request, me directory.User) error

func New(d Deps) http.Handler {
	s := &server{d}
	mux := http.NewServeMux()
	public := func(pattern string, h handler) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if err := h(w, r); err != nil {
				writeError(w, err)
			}
		})
	}
	signedIn := func(pattern string, h userHandler) {
		public(pattern, func(w http.ResponseWriter, r *http.Request) error {
			me, err := s.currentUser(r)
			if err != nil {
				return err
			}
			return h(w, r, me)
		})
	}

	public("GET /healthz", func(w http.ResponseWriter, r *http.Request) error {
		late, err := s.Queue.Late(r.Context(), time.Now().Add(-5*time.Minute))
		if err != nil {
			return err
		}
		if late {
			return apiError{503, "queue_late"}
		}
		w.WriteHeader(204)
		return nil
	})
	public("POST /api/twilio/sms", s.smsReceived)
	public("POST /api/twilio/voice", s.keyPressed)
	public("GET /api/heartbeat/{token}", s.heartbeat)
	public("POST /api/heartbeat/{token}", s.heartbeat)
	signedIn("POST /api/services/{id}/heartbeats", adminOnly(s.createHeartbeat))
	signedIn("DELETE /api/heartbeats/{id}", adminOnly(s.deleteHeartbeat))
	signedIn("PUT /api/services/{id}/maintenance", adminOnly(s.maintenance))
	signedIn("POST /api/alerts/bulk", s.bulk)
	signedIn("PUT /api/alerts/{id}/noise", s.noise)
	public("GET /api/status", s.status)
	public("GET /api/auth/{kind}/start", s.startSSO)
	public("GET /api/auth/{kind}/callback", s.finishSSO)
	signedIn("GET /api/logins", adminOnly(s.getLogins))
	signedIn("PUT /api/logins/{kind}", adminOnly(s.saveLogin))
	signedIn("PUT /api/password-login", adminOnly(s.setPasswordLogin))
	signedIn("GET /api/me/sessions", s.listSessions)
	signedIn("DELETE /api/me/sessions/{id}", s.revokeSession)
	signedIn("GET /api/messages", adminOnly(s.messages))
	signedIn("GET /api/report.csv", s.reportCSV)
	public("POST /api/setup", s.setup)
	public("POST /api/login", s.login)
	public("POST /api/logout", s.logout)
	signedIn("GET /api/me", s.me)
	signedIn("PATCH /api/me", s.updateMe)
	signedIn("PUT /api/me/password", s.changePassword)
	signedIn("GET /api/users", s.listUsers)
	signedIn("POST /api/users", adminOnly(s.createUser))
	signedIn("PATCH /api/users/{id}", adminOnly(s.updateUser))
	signedIn("GET /api/overview", adminOnly(s.overview))
	signedIn("GET /api/settings", adminOnly(s.getSettings))
	signedIn("PUT /api/settings", adminOnly(s.saveSettings))
	signedIn("GET /api/providers", adminOnly(s.listProviders))
	signedIn("PUT /api/providers/{kind}", adminOnly(s.saveProvider))
	signedIn("POST /api/providers/{kind}/test", adminOnly(s.testProvider))
	signedIn("GET /api/services", adminOnly(s.listServices))
	signedIn("POST /api/services", adminOnly(s.createService))
	signedIn("PATCH /api/services/{id}", adminOnly(s.updateService))
	signedIn("DELETE /api/services/{id}", adminOnly(s.deleteService))
	signedIn("POST /api/services/{id}/keys", adminOnly(s.createKey))
	signedIn("DELETE /api/keys/{id}", adminOnly(s.revokeKey))
	public("POST /api/ingest/{kind}", s.receive)
	signedIn("GET /api/report", s.report)
	signedIn("GET /api/alerts", s.listAlerts)
	signedIn("GET /api/alerts/{id}", s.getAlert)
	signedIn("POST /api/alerts/{id}/ack", s.moveAlert("acked"))
	signedIn("POST /api/alerts/{id}/close", s.moveAlert("closed"))
	signedIn("GET /api/teams", s.listTeams)
	signedIn("POST /api/teams", adminOnly(s.createTeam))
	signedIn("GET /api/teams/{id}", s.getTeam)
	signedIn("PATCH /api/teams/{id}", s.managing(s.updateTeam))
	signedIn("DELETE /api/teams/{id}", adminOnly(s.deleteTeam))
	signedIn("POST /api/teams/{id}/members", s.managing(s.addMembers))
	signedIn("PUT /api/teams/{id}/members/{userId}", s.managing(s.setMember))
	signedIn("DELETE /api/teams/{id}/members/{userId}", s.managing(s.removeMember))
	signedIn("GET /api/teams/{id}/schedules", s.listSchedules)
	signedIn("POST /api/teams/{id}/schedules", s.managing(s.createSchedule))
	signedIn("GET /api/schedules/{id}", s.getSchedule)
	signedIn("PUT /api/schedules/{id}", s.updateSchedule)
	signedIn("DELETE /api/schedules/{id}", s.deleteSchedule)
	signedIn("GET /api/schedules/{id}/shifts", s.scheduleShifts)
	signedIn("POST /api/schedules/{id}/overrides", s.createOverride)
	signedIn("DELETE /api/overrides/{id}", s.deleteOverride)
	signedIn("GET /api/organize", s.organized)
	signedIn("PUT /api/favorites", s.favorite)
	signedIn("PUT /api/labels/{kind}/{id}", s.setLabels)
	signedIn("GET /api/oncall", s.onCall)
	signedIn("POST /api/schedules/{id}/temporaries", s.createTemporary)
	signedIn("DELETE /api/schedules/{id}/temporaries/{temporary}", s.deleteTemporary)
	signedIn("GET /api/schedules/{id}/notices", s.getNotices)
	signedIn("POST /api/schedules/{id}/notices", s.createNotice)
	signedIn("DELETE /api/schedules/{id}/notices/{notice}", s.deleteNotice)
	signedIn("PUT /api/schedules/{id}/slack-group", s.setSlackGroup)
	signedIn("POST /api/schedules/{id}/subscriptions", s.createSubscription)
	signedIn("GET /api/me/subscriptions", s.listSubscriptions)
	signedIn("DELETE /api/me/subscriptions/{id}", s.deleteSubscription)
	signedIn("POST /api/me/calendar-token", s.createFeedToken)
	signedIn("DELETE /api/me/calendar-token", s.deleteFeedToken)
	public("GET /ical/{file}", s.feed)
	signedIn("GET /api/services/names", s.serviceNames)
	signedIn("PUT /api/services/{id}/policy", adminOnly(s.setServicePolicy))
	signedIn("GET /api/teams/{id}/policies", s.listPolicies)
	signedIn("POST /api/teams/{id}/policies", s.managing(s.createPolicy))
	signedIn("PUT /api/policies/{id}", s.updatePolicy)
	signedIn("DELETE /api/policies/{id}", s.deletePolicy)
	signedIn("GET /api/channels", s.channels)
	signedIn("GET /api/me/notifications", s.getNotifications)
	signedIn("PUT /api/me/notifications", s.saveNotifications)
	signedIn("POST /api/me/contacts", s.addContact)
	signedIn("POST /api/me/contacts/{id}/code", s.resendCode)
	signedIn("POST /api/me/contacts/{id}/verify", s.verifyContact)
	signedIn("DELETE /api/me/contacts/{id}", s.deleteContact)
	signedIn("POST /api/alerts", s.createAlert)
	signedIn("POST /api/alerts/{id}/comments", s.commentAlert)
	signedIn("POST /api/alerts/{id}/escalate", s.escalateAlert)
	public("GET /api/ack/{token}", s.showLinked)
	public("POST /api/ack/{token}/{action}", s.actLinked)
	public("/api/", func(http.ResponseWriter, *http.Request) error { return errNotFound })

	return csrf(mux)
}

// csrf rejects mutations without a custom header, which a cross-site page
// cannot send without a CORS preflight that this server never approves.
func csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead ||
			strings.HasPrefix(r.URL.Path, "/api/ingest/") ||
			strings.HasPrefix(r.URL.Path, "/api/twilio/") // signed by Twilio
		safe = safe || strings.HasPrefix(r.URL.Path, "/api/heartbeat/") // the token is the credential
		if !safe && r.Header.Get("X-Requested-With") != "seriema" {
			writeError(w, errForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) currentUser(r *http.Request) (directory.User, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return directory.User{}, errUnauthorized
	}
	id, err := s.Sessions.UserID(r.Context(), c.Value)
	if err == auth.ErrNoSession {
		return directory.User{}, errUnauthorized
	}
	if err != nil {
		return directory.User{}, err
	}
	return s.Store.User(r.Context(), id)
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request, userID string) error {
	token, err := s.Sessions.Create(r.Context(), userID, clientOf(r))
	if err != nil {
		return err
	}
	s.setCookie(w, token, int(s.Sessions.TTL.Seconds()))
	return nil
}

func (s *server) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: s.SecureCookies, SameSite: http.SameSiteLaxMode})
}
