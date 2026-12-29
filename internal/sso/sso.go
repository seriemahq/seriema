// Package sso signs a person in through an OpenID Connect provider or GitHub.
package sso

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/seriemahq/seriema/internal/settings"
)

var (
	ErrNotAllowed = errors.New("this account may not sign in here")
	ErrProvider   = errors.New("the provider did not complete the sign-in")
)

// Identity is who the provider says the person is.
type Identity struct{ Subject, Email, Name string }

// Flow is what has to be remembered between leaving and coming back.
type Flow struct{ State, Nonce, Verifier string }

func NewFlow() Flow { return Flow{rand.Text(), rand.Text(), rand.Text() + rand.Text()} }

var client = &http.Client{Timeout: 10 * time.Second}

func call(ctx context.Context, method, target, bearer string, form url.Values, basic []string, out any) error {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return ErrProvider
	}
	req.Header.Set("Accept", "application/json")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if len(basic) == 2 {
		req.SetBasicAuth(url.QueryEscape(basic[0]), url.QueryEscape(basic[1]))
	}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: unreachable", ErrProvider)
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("%w: %s answered %d", ErrProvider, req.URL.Path, res.StatusCode)
	}
	if out != nil && json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) != nil {
		return fmt.Errorf("%w: unreadable answer", ErrProvider)
	}
	return nil
}

type discovery struct {
	Issuer   string `json:"issuer"`
	Auth     string `json:"authorization_endpoint"`
	Token    string `json:"token_endpoint"`
	UserInfo string `json:"userinfo_endpoint"`
}

func discover(ctx context.Context, issuer string) (discovery, error) {
	var d discovery
	err := call(ctx, "GET", strings.TrimSuffix(issuer, "/")+"/.well-known/openid-configuration", "", nil, nil, &d)
	if err == nil && (strings.TrimSuffix(d.Issuer, "/") != strings.TrimSuffix(issuer, "/") || d.Auth == "" || d.Token == "") {
		err = fmt.Errorf("%w: discovery does not match the issuer", ErrProvider)
	}
	return d, err
}

func github(c settings.LoginConfig) (web, api string) {
	if c.Issuer == "" {
		return "https://github.com", "https://api.github.com"
	}
	base := strings.TrimSuffix(c.Issuer, "/")
	return base, base + "/api/v3"
}

// AuthURL is where the person is sent to prove who they are.
func AuthURL(ctx context.Context, c settings.LoginConfig, redirect string, f Flow) (string, error) {
	sum := sha256.Sum256([]byte(f.Verifier))
	q := url.Values{"client_id": {c.ClientID}, "redirect_uri": {redirect}, "response_type": {"code"}, "state": {f.State},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}}
	if c.Kind == "github" {
		web, _ := github(c)
		q.Set("scope", "read:user user:email read:org")
		return web + "/login/oauth/authorize?" + q.Encode(), nil
	}
	d, err := discover(ctx, c.Issuer)
	if err != nil {
		return "", err
	}
	q.Set("nonce", f.Nonce)
	scopes := settings.List(c.Scopes)
	for _, s := range []string{"openid", "profile", "email"} {
		if !slices.Contains(scopes, s) {
			scopes = append(scopes, s)
		}
	}
	q.Set("scope", strings.Join(scopes, " "))
	sep := "?"
	if strings.Contains(d.Auth, "?") {
		sep = "&"
	}
	return d.Auth + sep + q.Encode(), nil
}

// Exchange trades the code for the identity of the person.
func Exchange(ctx context.Context, c settings.LoginConfig, secret, redirect, code string, f Flow) (Identity, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect},
		"code_verifier": {f.Verifier}}
	if c.Kind == "github" {
		return fromGitHub(ctx, c, secret, form)
	}
	d, err := discover(ctx, c.Issuer)
	if err != nil {
		return Identity{}, err
	}
	var token struct {
		ID     string `json:"id_token"`
		Access string `json:"access_token"`
	}
	if err := call(ctx, "POST", d.Token, "", form, []string{c.ClientID, secret}, &token); err != nil {
		return Identity{}, err
	}
	// The ID token came straight from the token endpoint over TLS, which the
	// OpenID Connect core specification (3.1.3.7) accepts in place of checking
	// its signature. Its claims are still checked.
	claims, err := payload(token.ID)
	if err != nil {
		return Identity{}, err
	}
	audience := []string{}
	switch a := claims["aud"].(type) {
	case string:
		audience = []string{a}
	case []any:
		for _, v := range a {
			audience = append(audience, fmt.Sprint(v))
		}
	}
	exp, _ := claims["exp"].(float64)
	switch {
	case claims["iss"] != d.Issuer, !slices.Contains(audience, c.ClientID),
		int64(exp) < time.Now().Unix(), claims["nonce"] != f.Nonce:
		return Identity{}, fmt.Errorf("%w: the ID token is not for this sign-in", ErrProvider)
	}
	sub, _ := claims["sub"].(string)
	mailClaim, nameClaim := or(c.MailClaim, "email"), or(c.NameClaim, "name")
	if claims[mailClaim] == nil && d.UserInfo != "" {
		var info map[string]any
		if err := call(ctx, "GET", d.UserInfo, token.Access, nil, nil, &info); err != nil {
			return Identity{}, err
		}
		if info["sub"] != sub {
			return Identity{}, fmt.Errorf("%w: user info is for someone else", ErrProvider)
		}
		claims = info
	}
	email, _ := claims[mailClaim].(string)
	name, _ := claims[nameClaim].(string)
	verified := claims["email_verified"] == true || claims["email_verified"] == "true"
	if sub == "" || email == "" || !verified && !c.TrustMail {
		return Identity{}, ErrNotAllowed
	}
	return Identity{sub, email, name}, allowedDomain(c, email)
}

func fromGitHub(ctx context.Context, c settings.LoginConfig, secret string, form url.Values) (Identity, error) {
	web, api := github(c)
	form.Set("client_id", c.ClientID)
	form.Set("client_secret", secret)
	var token struct {
		Access string `json:"access_token"`
	}
	if err := call(ctx, "POST", web+"/login/oauth/access_token", "", form, nil, &token); err != nil {
		return Identity{}, err
	}
	if token.Access == "" {
		return Identity{}, ErrProvider
	}
	var user struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
	}
	if err := call(ctx, "GET", api+"/user", token.Access, nil, nil, &user); err != nil {
		return Identity{}, err
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := call(ctx, "GET", api+"/user/emails", token.Access, nil, nil, &emails); err != nil {
		return Identity{}, err
	}
	id := Identity{Subject: strconv.FormatInt(user.ID, 10), Name: or(user.Name, user.Login)}
	for _, e := range emails {
		if e.Primary && e.Verified {
			id.Email = e.Email
		}
	}
	if user.ID == 0 || id.Email == "" {
		return Identity{}, ErrNotAllowed
	}
	users, orgs := settings.List(c.Users), settings.List(c.Orgs)
	allowed := len(users) == 0 && len(orgs) == 0 || slices.Contains(users, strings.ToLower(user.Login))
	if !allowed && len(orgs) > 0 {
		var mine []struct {
			Login string `json:"login"`
		}
		if err := call(ctx, "GET", api+"/user/orgs?per_page=100", token.Access, nil, nil, &mine); err != nil {
			return Identity{}, err
		}
		for _, o := range mine {
			allowed = allowed || slices.Contains(orgs, strings.ToLower(o.Login))
		}
	}
	if !allowed {
		return Identity{}, ErrNotAllowed
	}
	return id, allowedDomain(c, id.Email)
}

func allowedDomain(c settings.LoginConfig, email string) error {
	domains := settings.List(c.Domains)
	_, domain, _ := strings.Cut(strings.ToLower(email), "@")
	if len(domains) > 0 && !slices.Contains(domains, domain) {
		return ErrNotAllowed
	}
	return nil
}

func payload(token string) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("%w: no ID token", ErrProvider)
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	var claims map[string]any
	if err != nil || json.Unmarshal(raw, &claims) != nil {
		return nil, fmt.Errorf("%w: unreadable ID token", ErrProvider)
	}
	return claims, nil
}

func or(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
