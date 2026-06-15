package models

import (
	"encoding/json"
	"strings"
	"testing"
)

// loginMatches mirrors the comparison CheckLogin performs: a plaintext password
// is accepted iff its hash equals the value stored in the database. Keeping a
// local copy of this rule lets the regression tests assert the login behavior
// without standing up a database or the beego stack.
func loginMatches(stored, plaintext string) bool {
	return stored == HashPassword(plaintext)
}

// TestHashPasswordIsStableAndBackwardCompatible guards the hashing rule itself.
// Existing accounts were stored with md5(plaintext); if HashPassword ever
// diverged from that, every old user would be locked out. The expected value is
// the well-known md5 hex of "secret".
func TestHashPasswordIsStableAndBackwardCompatible(t *testing.T) {
	const knownMD5OfSecret = "5ebe2294ecd0e0f08eab7690d2a6ee69"
	if got := HashPassword("secret"); got != knownMD5OfSecret {
		t.Fatalf("HashPassword(\"secret\") = %q, want %q (old accounts would break)", got, knownMD5OfSecret)
	}
	if HashPassword("a") == HashPassword("b") {
		t.Fatal("HashPassword must produce distinct hashes for distinct inputs")
	}
}

// TestResolveUpdatedPasswordKeepsExistingWhenNoneSubmitted covers requirement 2:
// an update that submits no new password (empty/zero value) must preserve the
// stored hash exactly, never writing an empty value or re-hashing it.
func TestResolveUpdatedPasswordKeepsExistingWhenNoneSubmitted(t *testing.T) {
	existing := HashPassword("oldpass")

	got := ResolveUpdatedPassword("", existing)

	if got != existing {
		t.Fatalf("expected stored hash to be preserved, got %q want %q", got, existing)
	}
	// The preserved value must never be a hash of empty string.
	if got == HashPassword("") {
		t.Fatal("empty/zero password was written back instead of preserving the original")
	}
}

// TestResolveUpdatedPasswordHashesNewPlaintextExactlyOnce covers the no-double
// -hash guarantee: a freshly submitted plaintext is hashed once, and the result
// is never the hash of the already-stored hash.
func TestResolveUpdatedPasswordHashesNewPlaintextExactlyOnce(t *testing.T) {
	existing := HashPassword("oldpass")

	got := ResolveUpdatedPassword("newpass", existing)

	if want := HashPassword("newpass"); got != want {
		t.Fatalf("new plaintext not hashed once: got %q want %q", got, want)
	}
	if got == existing {
		t.Fatal("new password unexpectedly equals the previously stored hash")
	}
	if got == HashPassword(existing) {
		t.Fatal("password was double-hashed (hash of the stored hash)")
	}
}

// TestProfileOnlyUpdateDoesNotBreakLogin covers requirements 2 and 5: a user who
// updates only profile fields (no password submitted) must still be able to log
// in with their original password afterwards.
func TestProfileOnlyUpdateDoesNotBreakLogin(t *testing.T) {
	// An existing account, as it lives in the DB before the update.
	stored := HashPassword("oldpass")

	// Update arrives with no password (e.g. only the name changed).
	updatedPassword := ResolveUpdatedPassword("", stored)

	if !loginMatches(updatedPassword, "oldpass") {
		t.Fatal("login with the original password broke after a profile-only update")
	}
}

// TestExplicitPasswordChangeMakesNewPasswordUsable covers requirements 3 and 5:
// after an explicit password change the new password works and the old one no
// longer does.
func TestExplicitPasswordChangeMakesNewPasswordUsable(t *testing.T) {
	stored := HashPassword("oldpass")

	updatedPassword := ResolveUpdatedPassword("newpass", stored)

	if !loginMatches(updatedPassword, "newpass") {
		t.Fatal("new password does not work after an explicit password change")
	}
	if loginMatches(updatedPassword, "oldpass") {
		t.Fatal("old password still works after it was explicitly changed")
	}
}

// TestUserResponseOmitsPassword covers requirement 1 for single-object reads:
// the response shape must drop Password while keeping the other public fields.
func TestUserResponseOmitsPassword(t *testing.T) {
	u := Users{
		Id:         7,
		Email:      "fish@example.com",
		Password:   HashPassword("secret"),
		FirstName:  "Nemo",
		SecondName: "Clown",
		Phone:      "12345",
	}

	out := mustJSON(t, u.ToResponse())

	if strings.Contains(out, "Password") {
		t.Fatalf("ToResponse() leaked password field: %s", out)
	}
	if strings.Contains(out, u.Password) {
		t.Fatalf("ToResponse() leaked password hash value: %s", out)
	}
	for _, field := range []string{"Id", "Email", "FirstName", "SecondName", "Phone"} {
		if !strings.Contains(out, field) {
			t.Fatalf("ToResponse() dropped expected field %q: %s", field, out)
		}
	}
}

// TestToUserResponseListStripsPasswordFromBothShapes covers requirement 1 for
// list reads across both forms GetAllUsers can return: full Users structs and
// field-limited maps.
func TestToUserResponseListStripsPasswordFromBothShapes(t *testing.T) {
	full := Users{Id: 1, Email: "a@b.c", Password: HashPassword("pw"), FirstName: "A"}
	limited := map[string]interface{}{
		"Email":    "a@b.c",
		"Password": HashPassword("pw"),
	}

	sanitized := ToUserResponseList([]interface{}{full, limited})

	out := mustJSON(t, sanitized)
	if strings.Contains(out, "Password") {
		t.Fatalf("ToUserResponseList leaked password key: %s", out)
	}
	if strings.Contains(out, HashPassword("pw")) {
		t.Fatalf("ToUserResponseList leaked password hash value: %s", out)
	}
	if !strings.Contains(out, "Email") {
		t.Fatalf("ToUserResponseList dropped non-sensitive fields: %s", out)
	}

	// The map case must be mutated in place so the password key is gone.
	if _, present := limited["Password"]; present {
		t.Fatal("password key still present on the field-limited map result")
	}
	if _, present := limited["Email"]; !present {
		t.Fatal("non-sensitive key was dropped from the field-limited map result")
	}
}

func mustJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	return string(b)
}
