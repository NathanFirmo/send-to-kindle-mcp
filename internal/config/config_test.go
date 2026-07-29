package config

import "testing"

func TestResolveRequiresKindleRecipient(t *testing.T) {
	t.Setenv("SEND_TO_KINDLE_SMTP_USERNAME", "sender@example.com")
	t.Setenv("SEND_TO_KINDLE_SMTP_PASSWORD", "password")

	_, err := Resolve(Overrides{})
	if err == nil {
		t.Fatal("expected missing Kindle recipient error")
	}
}

func TestResolveDefaultsFromToUsername(t *testing.T) {
	t.Setenv("SEND_TO_KINDLE_SMTP_USERNAME", "sender@example.com")
	t.Setenv("SEND_TO_KINDLE_SMTP_PASSWORD", "password")
	t.Setenv("SEND_TO_KINDLE_TO", "kindle@example.com")

	cfg, err := Resolve(Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.From != "sender@example.com" {
		t.Fatalf("expected From to default to username, got %q", cfg.From)
	}
	if cfg.KindleTo != "kindle@example.com" {
		t.Fatalf("expected KindleTo from env, got %q", cfg.KindleTo)
	}
}

func TestResolveAllowsOverrides(t *testing.T) {
	cfg, err := Resolve(Overrides{
		SMTPHost: "smtp.example.com",
		SMTPPort: 465,
		Username: "override-user@example.com",
		Password: "override-password",
		From:     "override-from@example.com",
		KindleTo: "override-kindle@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SMTPHost != "smtp.example.com" {
		t.Fatalf("expected SMTPHost override, got %q", cfg.SMTPHost)
	}
	if cfg.SMTPPort != 465 {
		t.Fatalf("expected SMTPPort override, got %d", cfg.SMTPPort)
	}
	if cfg.Username != "override-user@example.com" {
		t.Fatalf("expected Username override, got %q", cfg.Username)
	}
	if cfg.Password != "override-password" {
		t.Fatalf("expected Password override, got %q", cfg.Password)
	}
	if cfg.From != "override-from@example.com" {
		t.Fatalf("expected From override, got %q", cfg.From)
	}
	if cfg.KindleTo != "override-kindle@example.com" {
		t.Fatalf("expected KindleTo override, got %q", cfg.KindleTo)
	}
}
