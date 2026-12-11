package service

import (
	"net/url"
	"testing"
)

func TestLogoutReturnsToFrontendRoot(t *testing.T) {
	s := &SSOService{cfg: SSOConfig{BaseURL: "https://sso.example", ClientID: "kompu-web", PostLogoutRedirectURI: "https://kompu.example/login"}}
	target, err := s.LogoutURL("/items?page=2")
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(target)
	if u.Query().Get("post_logout_redirect_uri") != "https://kompu.example/" || u.Query().Get("cancel_return") != "/items?page=2" {
		t.Fatal(target)
	}
}
