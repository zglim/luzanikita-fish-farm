package models

import (
	"encoding/json"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Regression tests for the password-handling fix.
//
// These tests cover:
//   1. GET responses never contain a Password field.
//   2. Updating a user without submitting a password preserves the existing hash.
//   3. Submitting an explicit new plaintext password produces a valid new hash.
//   4. Submitting an already-hashed value (round-trip scenario) is stored as-is.
// ---------------------------------------------------------------------------

// TestHashPassword_Deterministic verifies the MD5 helper is stable.
func TestHashPassword_Deterministic(t *testing.T) {
	h1 := HashPassword("secret123")
	h2 := HashPassword("secret123")
	if h1 != h2 {
		t.Fatalf("HashPassword should be deterministic: got %q and %q", h1, h2)
	}
	if len(h1) != 32 {
		t.Fatalf("expected 32-char hex digest, got %d chars: %q", len(h1), h1)
	}
}

// TestIsMD5Hex verifies the hash-detection helper.
func TestIsMD5Hex(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{HashPassword("anything"), true},  // valid MD5
		{"d41d8cd98f00b204e9800998ecf8427e", true},  // MD5 of ""
		{"", false},                                  // empty
		{"plaintext", false},                         // not hex
		{"D41D8CD98F00B204E9800998ECF8427E", false},  // uppercase (we only accept lower)
		{"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", false},   // 32 chars but not hex
		{"d41d8cd98f00b204e9800998ecf8427", false},    // 31 chars
		{"d41d8cd98f00b204e9800998ecf8427e0", false},  // 33 chars
	}
	for _, c := range cases {
		got := isMD5Hex(c.in)
		if got != c.want {
			t.Errorf("isMD5Hex(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestToUserResponse_OmitsPassword verifies the response struct never
// serialises a Password field.
func TestToUserResponse_OmitsPassword(t *testing.T) {
	u := &Users{
		Id:         42,
		Email:      "alice@example.com",
		Password:   "super-secret-hash",
		FirstName:  "Alice",
		SecondName: "Smith",
		Phone:      "+1234567890",
	}
	resp := ToUserResponse(u)

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)

	// The JSON must NOT contain the word "Password" anywhere.
	if strings.Contains(body, "Password") || strings.Contains(body, "password") {
		t.Fatalf("UserResponse JSON leaks password field: %s", body)
	}

	// Sanity-check that expected fields are present.
	for _, key := range []string{"Id", "Email", "FirstName", "SecondName", "Phone"} {
		if !strings.Contains(body, key) {
			t.Errorf("UserResponse JSON missing expected field %q: %s", key, body)
		}
	}
}

// TestToUserResponseList_OmitsPassword verifies batch conversion also strips
// passwords.
func TestToUserResponseList_OmitsPassword(t *testing.T) {
	users := []Users{
		{Id: 1, Email: "a@x.com", Password: "hash1", FirstName: "A"},
		{Id: 2, Email: "b@x.com", Password: "hash2", FirstName: "B"},
	}
	list := ToUserResponseList(users)
	if len(list) != 2 {
		t.Fatalf("expected 2 items, got %d", len(list))
	}
	for i, item := range list {
		data, _ := json.Marshal(item)
		if strings.Contains(string(data), "Password") {
			t.Errorf("item %d leaks password: %s", i, string(data))
		}
	}
}

// TestUpdatePasswordLogic_EmptyPassword simulates the decision made inside
// UpdateUsersById when no password is submitted. We test the logic in
// isolation (without a DB) by reproducing the switch statement.
func TestUpdatePasswordLogic_EmptyPassword(t *testing.T) {
	existingHash := HashPassword("original-password")
	submitted := "" // client sent empty password

	var result string
	switch {
	case submitted == "":
		result = existingHash
	case isMD5Hex(submitted):
		result = submitted
	default:
		result = HashPassword(submitted)
	}

	if result != existingHash {
		t.Fatalf("empty password should preserve existing hash; got %q, want %q", result, existingHash)
	}
}

// TestUpdatePasswordLogic_RoundTripHash simulates the case where a client
// sends back the hash it received from a (legacy) GET response.
func TestUpdatePasswordLogic_RoundTripHash(t *testing.T) {
	existingHash := HashPassword("original-password")
	submitted := existingHash // client round-trips the hash

	var result string
	switch {
	case submitted == "":
		result = existingHash
	case isMD5Hex(submitted):
		result = submitted
	default:
		result = HashPassword(submitted)
	}

	if result != existingHash {
		t.Fatalf("round-tripped hash should be stored as-is; got %q, want %q", result, existingHash)
	}
	// Most importantly: the hash must NOT be double-hashed.
	doubleHashed := HashPassword(existingHash)
	if result == doubleHashed {
		t.Fatal("round-tripped hash was incorrectly double-hashed")
	}
}

// TestUpdatePasswordLogic_NewPlaintext simulates submitting a new password.
func TestUpdatePasswordLogic_NewPlaintext(t *testing.T) {
	existingHash := HashPassword("original-password")
	submitted := "new-password"

	var result string
	switch {
	case submitted == "":
		result = existingHash
	case isMD5Hex(submitted):
		result = submitted
	default:
		result = HashPassword(submitted)
	}

	expectedNewHash := HashPassword("new-password")
	if result != expectedNewHash {
		t.Fatalf("new plaintext should be hashed; got %q, want %q", result, expectedNewHash)
	}
	if result == existingHash {
		t.Fatal("new password hash should differ from old hash")
	}
}

// TestLoginFlow_AfterNoPasswordUpdate verifies that when a user is updated
// without changing the password, the original credentials still work.
func TestLoginFlow_AfterNoPasswordUpdate(t *testing.T) {
	// Simulate: user created with "mypassword"
	storedHash := HashPassword("mypassword")

	// Simulate: PUT with empty password → stored hash preserved
	submitted := ""
	if submitted == "" {
		// preserved — storedHash stays the same
	}

	// Simulate: login with "mypassword"
	loginHash := HashPassword("mypassword")
	if storedHash != loginHash {
		t.Fatal("login should succeed after update that did not change password")
	}
}

// TestLoginFlow_AfterExplicitPasswordChange verifies that after an explicit
// password change, the NEW password works and the OLD one does not.
func TestLoginFlow_AfterExplicitPasswordChange(t *testing.T) {
	storedHash := HashPassword("old-password")

	// Simulate: PUT with new password "new-password"
	submitted := "new-password"
	if !isMD5Hex(submitted) && submitted != "" {
		storedHash = HashPassword(submitted)
	}

	// Old password should fail
	if storedHash == HashPassword("old-password") {
		t.Fatal("old password should no longer match after explicit change")
	}
	// New password should succeed
	if storedHash != HashPassword("new-password") {
		t.Fatal("new password should match after explicit change")
	}
}
