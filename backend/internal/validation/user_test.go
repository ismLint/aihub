package validation

import "testing"

func TestUsernameValidation(t *testing.T) {
	for _, value := range []string{"ab", "has-dash", "has space", "ümlaut"} {
		if err := Username(value); err == nil {
			t.Errorf("Username(%q) unexpectedly succeeded", value)
		}
	}
	for _, value := range []string{"abc", "user_01"} {
		if err := Username(value); err != nil {
			t.Errorf("Username(%q) = %v", value, err)
		}
	}
}

func TestEmailValidation(t *testing.T) {
	if got, err := Email("Test@Example.COM"); err != nil || got != "test@example.com" {
		t.Fatalf("normalized email = %q, %v", got, err)
	}
	for _, value := range []string{"", "missing-at.example", "Name <a@example.com>", " a@example.com"} {
		if _, err := Email(value); err == nil {
			t.Errorf("Email(%q) unexpectedly succeeded", value)
		}
	}
}

func TestPasswordValidation(t *testing.T) {
	if err := Password("short"); err == nil {
		t.Fatal("short password unexpectedly succeeded")
	}
	if err := Password("SecurePassword123!"); err != nil {
		t.Fatal(err)
	}
	if err := Password(string(make([]byte, PasswordMax+1))); err == nil {
		t.Fatal("oversized password unexpectedly succeeded")
	}
}
