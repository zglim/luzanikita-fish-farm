package models

import (
	"reflect"
	"testing"
)

// mustNotPanic fails the test if f panics. It guards the core regression: an
// unknown `fields`/`sortby`/filter name must produce a readable error, never a
// reflection/ORM panic.
func mustNotPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s panicked: %v", name, r)
		}
	}()
	f()
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// --- fields validation -----------------------------------------------------

func TestResolveListFields_UnknownFieldIsParamErrorNotPanic(t *testing.T) {
	var (
		canonical []string
		err       error
	)
	mustNotPanic(t, "ResolveListFields(unknown)", func() {
		canonical, err = ResolveListFields(new(Users), []string{"NoSuchField"})
	})
	if err == nil {
		t.Fatalf("expected error for unknown field, got nil (canonical=%v)", canonical)
	}
	if !IsListParamError(err) {
		t.Fatalf("expected listParamError (-> HTTP 400), got %T: %v", err, err)
	}
	if canonical != nil {
		t.Fatalf("expected nil canonical on error, got %v", canonical)
	}
}

func TestResolveListFields_EmptyReturnsNil(t *testing.T) {
	canonical, err := ResolveListFields(new(Users), nil)
	if err != nil || canonical != nil {
		t.Fatalf("expected (nil, nil) for empty fields, got (%v, %v)", canonical, err)
	}
}

func TestResolveListFields_AcceptsGoNameLowercaseAndColumn(t *testing.T) {
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"Email"}, []string{"Email"}},          // Go field name
		{[]string{"email"}, []string{"Email"}},          // lowercase alias
		{[]string{"first_name"}, []string{"FirstName"}}, // orm column alias
		{[]string{"id", "Email", "second_name"}, []string{"Id", "Email", "SecondName"}},
	}
	for _, c := range cases {
		got, err := ResolveListFields(new(Users), c.in)
		if err != nil {
			t.Fatalf("ResolveListFields(%v) unexpected error: %v", c.in, err)
		}
		if !equalStrings(got, c.want) {
			t.Fatalf("ResolveListFields(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestResolveListFields_AcceptsRelationField(t *testing.T) {
	// A top-level relation field (Farms.UserId) and its column alias must both
	// resolve, so projections on relation columns keep working.
	for _, in := range [][]string{{"UserId"}, {"user_id"}} {
		got, err := ResolveListFields(new(Farms), in)
		if err != nil {
			t.Fatalf("ResolveListFields(Farms, %v) unexpected error: %v", in, err)
		}
		if !equalStrings(got, []string{"UserId"}) {
			t.Fatalf("ResolveListFields(Farms, %v) = %v, want [UserId]", in, got)
		}
	}
}

// --- query (filter) validation ---------------------------------------------

func TestValidateQuery_UnknownFieldIsParamError(t *testing.T) {
	err := ValidateQuery(new(Users), map[string]string{"NoSuchField": "x"})
	if !IsListParamError(err) {
		t.Fatalf("expected listParamError for unknown filter field, got %T: %v", err, err)
	}
}

func TestValidateQuery_AcceptsScalarFieldsAndOperators(t *testing.T) {
	valid := []map[string]string{
		{"Email": "a@b.c"},
		{"email": "a@b.c"},        // lowercase alias
		{"first_name": "Bob"},     // column alias
		{"Email__icontains": "a"}, // scalar + operator
		{"Id__gt": "1"},
	}
	for _, q := range valid {
		if err := ValidateQuery(new(Users), q); err != nil {
			t.Fatalf("ValidateQuery(%v) unexpected error: %v", q, err)
		}
	}
}

func TestValidateQuery_RejectsBogusOperatorOnScalar(t *testing.T) {
	err := ValidateQuery(new(Users), map[string]string{"Email__bogus": "x"})
	if !IsListParamError(err) {
		t.Fatalf("expected listParamError for bad operator on scalar, got %T: %v", err, err)
	}
}

func TestValidateQuery_AllowsRelationTraversal(t *testing.T) {
	// Farms.UserId is a relation, so deeper paths and both "__"/"." separators
	// must be accepted (the ORM resolves the rest).
	valid := []map[string]string{
		{"UserId": "1"},
		{"UserId__Name": "Bob"},
		{"UserId.Name": "Bob"},
		{"UserId__Email__icontains": "a"},
	}
	for _, q := range valid {
		if err := ValidateQuery(new(Farms), q); err != nil {
			t.Fatalf("ValidateQuery(Farms, %v) unexpected error: %v", q, err)
		}
	}
}

// --- sortby / order validation ---------------------------------------------

func TestValidateSortBy_UnknownFieldIsParamError(t *testing.T) {
	err := ValidateSortBy(new(Users), []string{"NoSuchField"})
	if !IsListParamError(err) {
		t.Fatalf("expected listParamError for unknown sort field, got %T: %v", err, err)
	}
}

func TestValidateSortBy_AcceptsKnownAndRelationFields(t *testing.T) {
	if err := ValidateSortBy(new(Users), []string{"Email", "first_name"}); err != nil {
		t.Fatalf("ValidateSortBy(known) unexpected error: %v", err)
	}
	if err := ValidateSortBy(new(Farms), []string{"UserId.Name", "CreationDate"}); err != nil {
		t.Fatalf("ValidateSortBy(relation) unexpected error: %v", err)
	}
}

func TestBuildSortFields_Valid(t *testing.T) {
	cases := []struct {
		sortby []string
		order  []string
		want   []string
	}{
		{nil, nil, nil},
		{[]string{"Email"}, []string{"asc"}, []string{"Email"}},
		{[]string{"Email"}, []string{"desc"}, []string{"-Email"}},
		{[]string{"Email", "FirstName"}, []string{"asc", "desc"}, []string{"Email", "-FirstName"}},
		{[]string{"Email", "FirstName"}, []string{"desc"}, []string{"-Email", "-FirstName"}}, // single order applies to all
	}
	for _, c := range cases {
		got, err := BuildSortFields(c.sortby, c.order)
		if err != nil {
			t.Fatalf("BuildSortFields(%v,%v) unexpected error: %v", c.sortby, c.order, err)
		}
		if !equalStrings(got, c.want) {
			t.Fatalf("BuildSortFields(%v,%v) = %v, want %v", c.sortby, c.order, got, c.want)
		}
	}
}

func TestBuildSortFields_InvalidOrderIsParamError(t *testing.T) {
	if _, err := BuildSortFields([]string{"Email"}, []string{"sideways"}); !IsListParamError(err) {
		t.Fatalf("expected listParamError for invalid order value, got %T: %v", err, err)
	}
}

func TestBuildSortFields_SizeMismatchIsParamError(t *testing.T) {
	if _, err := BuildSortFields([]string{"Email", "FirstName"}, []string{"asc", "desc", "asc"}); !IsListParamError(err) {
		t.Fatalf("expected listParamError for sortby/order size mismatch, got %T: %v", err, err)
	}
}

func TestBuildSortFields_UnusedOrderIsParamError(t *testing.T) {
	if _, err := BuildSortFields(nil, []string{"asc"}); !IsListParamError(err) {
		t.Fatalf("expected listParamError for 'order' without 'sortby', got %T: %v", err, err)
	}
}

// --- projection ------------------------------------------------------------

func TestProjectFields_DoesNotPanicForCanonicalNames(t *testing.T) {
	u := Users{Id: 7, Email: "a@b.c", FirstName: "Bob"}
	var out map[string]interface{}
	mustNotPanic(t, "projectFields", func() {
		out = projectFields(reflect.ValueOf(u), []string{"Id", "Email", "FirstName"})
	})
	if out["Id"] != 7 || out["Email"] != "a@b.c" || out["FirstName"] != "Bob" {
		t.Fatalf("projectFields returned wrong values: %#v", out)
	}
	if _, extra := out["Password"]; extra {
		t.Fatalf("projectFields leaked unrequested field: %#v", out)
	}
}
