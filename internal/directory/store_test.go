package directory

import (
	"context"
	"errors"
	"testing"

	"github.com/seriemahq/seriema/internal/dbtest"
)

func newUser(email, role string) NewUser {
	return NewUser{Name: email, Email: email, PasswordHash: "h", Role: role, Language: "en", Timezone: "UTC"}
}

func TestFirstAdminOnlyOnce(t *testing.T) {
	s, ctx := NewStore(dbtest.New(t)), context.Background()
	u, err := s.CreateFirstAdmin(ctx, newUser("a@x.test", "member"))
	if err != nil || u.Role != "admin" {
		t.Fatalf("%+v %v", u, err)
	}
	if _, err := s.CreateFirstAdmin(ctx, newUser("b@x.test", "admin")); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

func TestEmailIsUniqueIgnoringCase(t *testing.T) {
	s, ctx := NewStore(dbtest.New(t)), context.Background()
	a, _ := s.CreateFirstAdmin(ctx, newUser("a@x.test", "admin"))
	if _, err := s.CreateUser(ctx, a.ID, newUser("A@X.test", "member")); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

func TestLastAdminIsProtected(t *testing.T) {
	s, ctx := NewStore(dbtest.New(t)), context.Background()
	a, _ := s.CreateFirstAdmin(ctx, newUser("a@x.test", "admin"))
	member, inactive := "member", false
	for _, p := range []UserPatch{{Role: &member}, {Active: &inactive}} {
		if _, err := s.UpdateUser(ctx, a.ID, a.ID, p); !errors.Is(err, ErrLastAdmin) {
			t.Fatalf("got %v", err)
		}
	}
	name := "Ana"
	got, err := s.UpdateUser(ctx, a.ID, a.ID, UserPatch{Name: &name})
	if err != nil || got.Name != "Ana" || got.Role != "admin" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestTeamsAndMembers(t *testing.T) {
	pool := dbtest.New(t)
	s, ctx := NewStore(pool), context.Background()
	a, _ := s.CreateFirstAdmin(ctx, newUser("a@x.test", "admin"))
	team, err := s.CreateTeam(ctx, a.ID, "Platform", "infra")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetMember(ctx, a.ID, team.ID, a.ID, "member"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.IsManager(ctx, team.ID, a.ID); ok {
		t.Fatal("member is not manager")
	}
	if err := s.SetMember(ctx, a.ID, team.ID, a.ID, "manager"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.IsManager(ctx, team.ID, a.ID); !ok {
		t.Fatal("expected manager")
	}
	members, _ := s.Members(ctx, team.ID)
	if len(members) != 1 || members[0].Role != "manager" {
		t.Fatalf("%+v", members)
	}
	if err := s.SetMember(ctx, a.ID, team.ID, "00000000-0000-7000-8000-000000000000", "member"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if err := s.DeleteTeam(ctx, a.ID, team.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Team(ctx, team.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	var n int
	_ = pool.QueryRow(ctx, "SELECT count(*) FROM audit_log WHERE target_type = 'team'").Scan(&n)
	if n != 4 {
		t.Fatalf("audit rows = %d, want 4", n)
	}
}
