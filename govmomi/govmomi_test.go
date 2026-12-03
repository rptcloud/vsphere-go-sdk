package govmomi

import "testing"

func TestBuildSDKURLEscapesCredentialsAndUsesDefaultPort(t *testing.T) {
	sdkURL, err := buildSDKURL("svc@domain.example", "p:a ss", "https://VC01.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if sdkURL.Host != "vc01.example.com:443" {
		t.Errorf("host = %q, want vc01.example.com:443", sdkURL.Host)
	}
	if sdkURL.Path != "/sdk" {
		t.Errorf("path = %q, want /sdk", sdkURL.Path)
	}
	username := sdkURL.User.Username()
	if username != "svc@domain.example" {
		t.Errorf("username = %q, want original username", username)
	}
	password, ok := sdkURL.User.Password()
	if !ok || password != "p:a ss" {
		t.Errorf("password = %q, present = %t; want original password", password, ok)
	}
}

func TestBuildSDKURLRequiresServer(t *testing.T) {
	if _, err := buildSDKURL("user", "password", ""); err == nil {
		t.Fatal("expected an empty server to return an error")
	}
}
