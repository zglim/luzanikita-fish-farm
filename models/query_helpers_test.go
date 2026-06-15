package models

import (
	"strings"
	"testing"
)

// --- ValidateFields ---

func TestValidateFields_ValidFields(t *testing.T) {
	err := ValidateFields([]string{"Id", "Email"}, UsersFields)
	if err != nil {
		t.Errorf("expected nil error for valid fields, got: %v", err)
	}
}

func TestValidateFields_EmptyFields(t *testing.T) {
	err := ValidateFields(nil, UsersFields)
	if err != nil {
		t.Errorf("expected nil error for nil fields, got: %v", err)
	}
}

func TestValidateFields_InvalidField_NoPanic(t *testing.T) {
	err := ValidateFields([]string{"NonExistentField"}, UsersFields)
	if err == nil {
		t.Error("expected error for invalid field, got nil")
	}
	if !strings.Contains(err.Error(), "NonExistentField") {
		t.Errorf("error should mention the invalid field, got: %v", err)
	}
}

func TestValidateFields_MixValidAndInvalid(t *testing.T) {
	err := ValidateFields([]string{"Id", "BadField", "Email"}, UsersFields)
	if err == nil {
		t.Error("expected error for mix of valid/invalid fields, got nil")
	}
	if !strings.Contains(err.Error(), "BadField") {
		t.Errorf("error should mention BadField, got: %v", err)
	}
}

func TestValidateFields_AllModels(t *testing.T) {
	tests := []struct {
		name   string
		fields FieldMap
		valid  string
	}{
		{"Users", UsersFields, "Email"},
		{"Farms", FarmsFields, "Name"},
		{"Plans", PlansFields, "Description"},
		{"Conditions", ConditionsFields, "Value"},
		{"Metrics", MetricsFields, "Name"},
		{"Products", ProductsFields, "Price"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFields([]string{tt.valid}, tt.fields)
			if err != nil {
				t.Errorf("expected valid field %q for %s, got: %v", tt.valid, tt.name, err)
			}
			err = ValidateFields([]string{"__bogus__"}, tt.fields)
			if err == nil {
				t.Errorf("expected error for bogus field on %s", tt.name)
			}
		})
	}
}

// --- ValidateSortbyFields ---

func TestValidateSortbyFields_Valid(t *testing.T) {
	err := ValidateSortbyFields([]string{"Id", "Name"}, MetricsFields)
	if err != nil {
		t.Errorf("expected nil, got: %v", err)
	}
}

func TestValidateSortbyFields_Invalid(t *testing.T) {
	err := ValidateSortbyFields([]string{"NoSuchField"}, MetricsFields)
	if err == nil {
		t.Error("expected error for invalid sortby field")
	}
	if !strings.Contains(err.Error(), "NoSuchField") {
		t.Errorf("error should mention NoSuchField, got: %v", err)
	}
}

// --- ValidateOrder ---

func TestValidateOrder_Valid(t *testing.T) {
	err := ValidateOrder([]string{"asc", "desc"})
	if err != nil {
		t.Errorf("expected nil, got: %v", err)
	}
}

func TestValidateOrder_Invalid(t *testing.T) {
	err := ValidateOrder([]string{"ascending"})
	if err == nil {
		t.Error("expected error for invalid order value")
	}
	if !strings.Contains(err.Error(), "ascending") {
		t.Errorf("error should mention invalid value, got: %v", err)
	}
}

// --- ValidateSortbyOrder ---

func TestValidateSortbyOrder_BothEmpty(t *testing.T) {
	err := ValidateSortbyOrder(nil, nil)
	if err != nil {
		t.Errorf("expected nil, got: %v", err)
	}
}

func TestValidateSortbyOrder_OrderWithoutSortby(t *testing.T) {
	err := ValidateSortbyOrder(nil, []string{"asc"})
	if err == nil {
		t.Error("expected error when order provided without sortby")
	}
}

func TestValidateSortbyOrder_Mismatch(t *testing.T) {
	err := ValidateSortbyOrder([]string{"Id", "Name"}, []string{"asc", "desc", "asc"})
	if err == nil {
		t.Error("expected error for mismatched sortby/order lengths")
	}
}

func TestValidateSortbyOrder_SingleOrderForMultipleSortby(t *testing.T) {
	err := ValidateSortbyOrder([]string{"Id", "Name"}, []string{"asc"})
	if err != nil {
		t.Errorf("expected nil (single order applies to all), got: %v", err)
	}
}

func TestValidateSortbyOrder_MatchingLengths(t *testing.T) {
	err := ValidateSortbyOrder([]string{"Id", "Name"}, []string{"asc", "desc"})
	if err != nil {
		t.Errorf("expected nil, got: %v", err)
	}
}

// --- ValidateQueryFields ---

func TestValidateQueryFields_Valid(t *testing.T) {
	q := map[string]string{"Email": "test@test.com"}
	err := ValidateQueryFields(q, UsersFields)
	if err != nil {
		t.Errorf("expected nil, got: %v", err)
	}
}

func TestValidateQueryFields_Invalid(t *testing.T) {
	q := map[string]string{"BogusField": "value"}
	err := ValidateQueryFields(q, UsersFields)
	if err == nil {
		t.Error("expected error for invalid query field")
	}
}

func TestValidateQueryFields_IsnullSuffix(t *testing.T) {
	q := map[string]string{"Descriptionisnull": "true"}
	err := ValidateQueryFields(q, FarmsFields)
	if err != nil {
		t.Errorf("expected nil for isnull suffix, got: %v", err)
	}
}

func TestValidateQueryFields_DotNotation(t *testing.T) {
	q := map[string]string{"UserId.Id": "1"}
	err := ValidateQueryFields(q, FarmsFields)
	if err != nil {
		t.Errorf("expected nil for dot notation on valid field, got: %v", err)
	}
}

func TestValidateQueryFields_DotNotationInvalid(t *testing.T) {
	q := map[string]string{"Bogus.Id": "1"}
	err := ValidateQueryFields(q, FarmsFields)
	if err == nil {
		t.Error("expected error for invalid dot notation field")
	}
}

// --- ExtractFields ---

func TestExtractFields_BasicExtraction(t *testing.T) {
	records := []Users{
		{Id: 1, Email: "a@b.com", FirstName: "Alice"},
		{Id: 2, Email: "c@d.com", FirstName: "Bob"},
	}
	result := ExtractFields(records, []string{"Id", "Email"}, UsersFields)
	if len(result) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result))
	}
	m0 := result[0].(map[string]interface{})
	if m0["Id"] != 1 {
		t.Errorf("expected Id=1, got %v", m0["Id"])
	}
	if m0["Email"] != "a@b.com" {
		t.Errorf("expected Email=a@b.com, got %v", m0["Email"])
	}
	// Should NOT contain FirstName since it wasn't requested
	if _, ok := m0["FirstName"]; ok {
		t.Error("FirstName should not be in result")
	}
}

func TestExtractFields_RelationField(t *testing.T) {
	records := []Farms{
		{Id: 1, Name: "Farm1", UserId: &Users{Id: 10}},
	}
	result := ExtractFields(records, []string{"Id", "UserId"}, FarmsFields)
	if len(result) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result))
	}
	m := result[0].(map[string]interface{})
	user, ok := m["UserId"].(*Users)
	if !ok {
		t.Fatalf("UserId should be *Users, got %T", m["UserId"])
	}
	if user.Id != 10 {
		t.Errorf("expected UserId.Id=10, got %d", user.Id)
	}
}

func TestExtractFields_EmptyFields(t *testing.T) {
	records := []Users{{Id: 1}}
	result := ExtractFields(records, []string{}, UsersFields)
	if len(result) != 0 {
		// Empty fields list should produce empty maps
		m := result[0].(map[string]interface{})
		if len(m) != 0 {
			t.Error("empty fields should produce empty maps")
		}
	}
}

// --- BuildOrderFields ---

func TestBuildOrderFields_NoSortby(t *testing.T) {
	result, err := BuildOrderFields(nil, nil, UsersFields)
	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty result, got: %v", result)
	}
}

func TestBuildOrderFields_Asc(t *testing.T) {
	result, err := BuildOrderFields([]string{"Id"}, []string{"asc"}, UsersFields)
	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
	if len(result) != 1 || result[0] != "Id" {
		t.Errorf("expected [Id], got: %v", result)
	}
}

func TestBuildOrderFields_Desc(t *testing.T) {
	result, err := BuildOrderFields([]string{"Id"}, []string{"desc"}, UsersFields)
	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
	if len(result) != 1 || result[0] != "-Id" {
		t.Errorf("expected [-Id], got: %v", result)
	}
}

func TestBuildOrderFields_SingleOrderMultipleSortby(t *testing.T) {
	result, err := BuildOrderFields([]string{"Id", "Email"}, []string{"desc"}, UsersFields)
	if err != nil {
		t.Errorf("expected nil error, got: %v", err)
	}
	if len(result) != 2 || result[0] != "-Id" || result[1] != "-Email" {
		t.Errorf("expected [-Id -Email], got: %v", result)
	}
}

func TestBuildOrderFields_InvalidSortField(t *testing.T) {
	_, err := BuildOrderFields([]string{"BogusField"}, []string{"asc"}, UsersFields)
	if err == nil {
		t.Error("expected error for invalid sort field")
	}
}

func TestBuildOrderFields_InvalidOrderValue(t *testing.T) {
	_, err := BuildOrderFields([]string{"Id"}, []string{"random"}, UsersFields)
	if err == nil {
		t.Error("expected error for invalid order value")
	}
}

// --- Field map completeness ---

func TestFieldMaps_ContainExpectedFields(t *testing.T) {
	userExpected := []string{"Id", "Email", "Password", "FirstName", "SecondName", "Phone"}
	for _, f := range userExpected {
		if _, ok := UsersFields[f]; !ok {
			t.Errorf("UsersFields missing %s", f)
		}
	}

	farmExpected := []string{"Id", "UserId", "Name", "Description", "CreationDate"}
	for _, f := range farmExpected {
		if _, ok := FarmsFields[f]; !ok {
			t.Errorf("FarmsFields missing %s", f)
		}
	}

	planExpected := []string{"Id", "UserId", "Name", "Description"}
	for _, f := range planExpected {
		if _, ok := PlansFields[f]; !ok {
			t.Errorf("PlansFields missing %s", f)
		}
	}

	condExpected := []string{"Id", "FarmId", "MetricId", "Value", "Date"}
	for _, f := range condExpected {
		if _, ok := ConditionsFields[f]; !ok {
			t.Errorf("ConditionsFields missing %s", f)
		}
	}

	metricExpected := []string{"Id", "Name", "Description"}
	for _, f := range metricExpected {
		if _, ok := MetricsFields[f]; !ok {
			t.Errorf("MetricsFields missing %s", f)
		}
	}

	productExpected := []string{"Id", "FarmId", "PlanId", "Name", "Description", "Quantity", "Price", "Date"}
	for _, f := range productExpected {
		if _, ok := ProductsFields[f]; !ok {
			t.Errorf("ProductsFields missing %s", f)
		}
	}
}
