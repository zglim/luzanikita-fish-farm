package models

import (
	"fmt"
	"reflect"
	"strings"
)

// FieldMap holds the mapping of valid field names for a model.
// Keys are accepted field names (as used in API parameters),
// values are the corresponding Go struct field names for reflection.
type FieldMap map[string]string

// ValidateFields checks that every requested field exists in the allowed map.
// Returns an error listing unknown fields, or nil if all are valid.
func ValidateFields(fields []string, allowed FieldMap) error {
	var unknown []string
	for _, f := range fields {
		if _, ok := allowed[f]; !ok {
			unknown = append(unknown, f)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("invalid field(s): %s", strings.Join(unknown, ", "))
	}
	return nil
}

// ValidateSortbyFields checks that every sort-by field exists in the allowed map.
func ValidateSortbyFields(sortby []string, allowed FieldMap) error {
	var unknown []string
	for _, f := range sortby {
		if _, ok := allowed[f]; !ok {
			unknown = append(unknown, f)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("invalid sort field(s): %s", strings.Join(unknown, ", "))
	}
	return nil
}

// ValidateQueryFields checks that every query key exists in the allowed map.
// Query keys may use dot notation (e.g. "UserId.Id") or "__isnull" suffix,
// so we strip those before checking.
func ValidateQueryFields(query map[string]string, allowed FieldMap) error {
	var unknown []string
	for k := range query {
		// Strip isnull suffix patterns like "FieldNameisnull" or "FieldName__isnull"
		base := k
		base = strings.TrimSuffix(base, "__isnull")
		base = strings.TrimSuffix(base, "isnull")
		// For dot notation like "UserId.Id", check the first segment
		if idx := strings.Index(base, "."); idx != -1 {
			base = base[:idx]
		}
		// Also strip double-underscore notation used for relation traversal
		if idx := strings.Index(base, "__"); idx != -1 {
			base = base[:idx]
		}
		if _, ok := allowed[base]; !ok {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("invalid query field(s): %s", strings.Join(unknown, ", "))
	}
	return nil
}

// ValidateOrder checks that order values are only "asc" or "desc".
func ValidateOrder(order []string) error {
	for _, o := range order {
		if o != "asc" && o != "desc" {
			return fmt.Errorf("invalid order value %q: must be 'asc' or 'desc'", o)
		}
	}
	return nil
}

// ValidateSortbyOrder checks the sortby/order combination constraints:
// - if sortby is empty, order must also be empty
// - if sortby is provided, order must have same length or exactly 1 element
func ValidateSortbyOrder(sortby, order []string) error {
	if len(sortby) == 0 {
		if len(order) != 0 {
			return fmt.Errorf("'order' parameter provided without 'sortby'")
		}
		return nil
	}
	if len(order) != 0 && len(order) != 1 && len(order) != len(sortby) {
		return fmt.Errorf("'sortby' has %d field(s) but 'order' has %d: must match or be 1", len(sortby), len(order))
	}
	return nil
}

// ExtractFields safely builds a map of field->value for each record,
// using the FieldMap to resolve struct field names.
// This replaces the unsafe reflect.FieldByName(fname).Interface() pattern.
func ExtractFields(records interface{}, fields []string, allowed FieldMap) []interface{} {
	var result []interface{}
	rv := reflect.ValueOf(records)
	if rv.Kind() != reflect.Slice {
		return result
	}
	for i := 0; i < rv.Len(); i++ {
		item := rv.Index(i)
		// Dereference if pointer
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}
		m := make(map[string]interface{})
		for _, fname := range fields {
			structField := allowed[fname]
			fv := item.FieldByName(structField)
			if fv.IsValid() {
				m[fname] = fv.Interface()
			}
		}
		result = append(result, m)
	}
	return result
}

// BuildOrderFields merges sortby and order slices into ORM-compatible order strings.
// Returns error if any order value is invalid.
func BuildOrderFields(sortby, order []string, allowed FieldMap) ([]string, error) {
	var sortFields []string
	if len(sortby) == 0 {
		return sortFields, nil
	}

	// Validate sortby fields
	if err := ValidateSortbyFields(sortby, allowed); err != nil {
		return nil, err
	}

	if len(sortby) == len(order) {
		for i, v := range sortby {
			orderby := ""
			if order[i] == "desc" {
				orderby = "-" + v
			} else if order[i] == "asc" {
				orderby = v
			} else {
				return nil, fmt.Errorf("invalid order value %q: must be 'asc' or 'desc'", order[i])
			}
			sortFields = append(sortFields, orderby)
		}
	} else if len(order) == 1 {
		for _, v := range sortby {
			orderby := ""
			if order[0] == "desc" {
				orderby = "-" + v
			} else if order[0] == "asc" {
				orderby = v
			} else {
				return nil, fmt.Errorf("invalid order value %q: must be 'asc' or 'desc'", order[0])
			}
			sortFields = append(sortFields, orderby)
		}
	}
	return sortFields, nil
}

// --- Field maps for each model ---

var UsersFields = FieldMap{
	"Id":         "Id",
	"Email":      "Email",
	"Password":   "Password",
	"FirstName":  "FirstName",
	"SecondName": "SecondName",
	"Phone":      "Phone",
}

var FarmsFields = FieldMap{
	"Id":           "Id",
	"UserId":       "UserId",
	"Name":         "Name",
	"Description":  "Description",
	"CreationDate": "CreationDate",
}

var PlansFields = FieldMap{
	"Id":          "Id",
	"UserId":      "UserId",
	"Name":        "Name",
	"Description": "Description",
}

var ConditionsFields = FieldMap{
	"Id":       "Id",
	"FarmId":   "FarmId",
	"MetricId": "MetricId",
	"Value":    "Value",
	"Date":     "Date",
}

var MetricsFields = FieldMap{
	"Id":          "Id",
	"Name":        "Name",
	"Description": "Description",
}

var ProductsFields = FieldMap{
	"Id":          "Id",
	"FarmId":      "FarmId",
	"PlanId":      "PlanId",
	"Name":        "Name",
	"Description": "Description",
	"Quantity":    "Quantity",
	"Price":       "Price",
	"Date":        "Date",
}
