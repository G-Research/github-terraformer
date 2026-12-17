package github

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/go-github/v67/github"
	"github.com/stretchr/testify/assert"
)

// TestHasExplicitTeamGrant verifies that a team with a direct team->repo grant
// is kept (GitHub returns 2xx), while a team whose access is only implicit via
// an organization role (e.g. the Security-manager role's "security-managers"
// team, for which GitHub returns 404) is treated as not granted.
func TestHasExplicitTeamGrant(t *testing.T) {
	mux := http.NewServeMux()
	// Explicit team->repo grant: 200 with a repository body.
	mux.HandleFunc("/orgs/testorg/teams/explicit-team/repos/testorg/testrepo", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1,"name":"testrepo"}`))
	})
	// Implicit (org-role) access only: 404.
	mux.HandleFunc("/orgs/testorg/teams/security-managers/repos/testorg/testrepo", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Not Found"}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := github.NewClient(nil)
	base, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatalf("parse base url: %v", err)
	}
	client.BaseURL = base

	explicit, err := hasExplicitTeamGrant(client, "testorg", "explicit-team", "testrepo")
	if err != nil {
		t.Fatalf("explicit grant check returned error: %v", err)
	}
	assert.True(t, explicit, "team with a direct grant should be kept")

	implicit, err := hasExplicitTeamGrant(client, "testorg", "security-managers", "testrepo")
	if err != nil {
		t.Fatalf("implicit grant check returned error: %v", err)
	}
	assert.False(t, implicit, "org-role team (404) should be treated as not granted")
}
