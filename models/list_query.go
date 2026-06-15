package models

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/astaxie/beego/orm"
)

// listParamError marks an error caused by invalid client-supplied list
// parameters (fields/query/sortby/order). Controllers use IsListParamError to
// map it to HTTP 400 instead of leaking a panic or a 500.
type listParamError struct{ msg string }

func (e *listParamError) Error() string { return e.msg }

func newListParamError(format string, a ...interface{}) error {
	return &listParamError{msg: fmt.Sprintf(format, a...)}
}

// IsListParamError reports whether err originates from invalid list parameters.
func IsListParamError(err error) bool {
	_, ok := err.(*listParamError)
	return ok
}

// recoveredListError converts a panic value (e.g. the ORM rejecting an invalid
// filter/sort path that slipped past the up-front checks) into a listParamError
// so the request fails as a readable 400 rather than crashing.
func recoveredListError(r interface{}) error {
	if err, ok := r.(error); ok {
		return newListParamError("Error: invalid list parameters: %s", err.Error())
	}
	return newListParamError("Error: invalid list parameters: %v", r)
}

// listOperators mirrors beego ORM's set of filter operators (see
// vendor/.../orm/db.go). A trailing path segment matching one of these is a
// comparison operator rather than a column name.
var listOperators = map[string]bool{
	"exact": true, "iexact": true, "contains": true, "icontains": true,
	"gt": true, "gte": true, "lt": true, "lte": true, "eq": true, "nq": true,
	"ne": true, "startswith": true, "endswith": true, "istartswith": true,
	"iendswith": true, "in": true, "between": true, "isnull": true,
}

func isOperator(s string) bool { return listOperators[s] }

// fieldAliasCache memoises the alias map per model struct type.
var fieldAliasCache sync.Map // reflect.Type -> map[string]string

// fieldAliases returns a map from every accepted alias to the canonical Go
// struct field name for the given model. Accepted aliases are the Go field name,
// its lowercase form, and the orm column name. This mirrors beego's
// fields.GetByAny lookup so that any name beego would accept also passes our
// validation, while letting us recover the exact Go field name for safe
// reflection.
func fieldAliases(model interface{}) map[string]string {
	t := reflect.Indirect(reflect.ValueOf(model)).Type()
	if cached, ok := fieldAliasCache.Load(t); ok {
		return cached.(map[string]string)
	}
	m := make(map[string]string)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" { // skip unexported fields
			continue
		}
		m[f.Name] = f.Name
		m[strings.ToLower(f.Name)] = f.Name
		if col := ormColumn(f); col != "" {
			m[col] = f.Name
		}
	}
	fieldAliasCache.Store(t, m)
	return m
}

// ormColumn extracts the column name from an `orm:"column(...)"` struct tag.
func ormColumn(f reflect.StructField) string {
	for _, part := range strings.Split(f.Tag.Get("orm"), ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "column(") && strings.HasSuffix(part, ")") {
			return part[len("column(") : len(part)-1]
		}
	}
	return ""
}

// resolveField validates a single requested name against the model and returns
// the canonical Go field name. ok is false when the name is unknown.
func resolveField(model interface{}, name string) (canonical string, ok bool) {
	canonical, ok = fieldAliases(model)[name]
	return
}

// isRelation reports whether the canonical field is a relation (a pointer to a
// related model), which may be traversed further in a filter/sort path.
func isRelation(model interface{}, canonical string) bool {
	t := reflect.Indirect(reflect.ValueOf(model)).Type()
	if sf, ok := t.FieldByName(canonical); ok {
		return sf.Type.Kind() == reflect.Ptr
	}
	return false
}

// ResolveListFields validates the requested `fields` projection for the model
// and returns the canonical Go field names to use both for column selection and
// for safe reflection. An unknown field yields a listParamError (HTTP 400),
// preventing the ORM/reflection panic that an unchecked field name would cause.
func ResolveListFields(model interface{}, fields []string) ([]string, error) {
	if len(fields) == 0 {
		return nil, nil
	}
	canonical := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		c, ok := resolveField(model, f)
		if !ok {
			return nil, newListParamError("Error: unknown field %q in 'fields'", f)
		}
		canonical = append(canonical, c)
	}
	return canonical, nil
}

// ValidateQuery checks that every filter key targets a known field/relation and
// uses a known operator, so invalid filters fail fast with a readable error
// instead of panicking deep inside the ORM. Relation traversal (e.g.
// "UserId.Name" / "UserId__Name") is permitted; the deeper path is left to the
// ORM, with the recover net as a backstop.
func ValidateQuery(model interface{}, query map[string]string) error {
	for k := range query {
		key := strings.Replace(k, ".", "__", -1)
		parts := strings.Split(key, "__")
		first := parts[0]
		canonical, ok := resolveField(model, first)
		if !ok {
			return newListParamError("Error: unknown filter field %q in 'query'", first)
		}
		if len(parts) == 1 {
			continue
		}
		// A scalar field cannot be traversed: the only valid extra segment is a
		// single comparison operator.
		if !isRelation(model, canonical) {
			if len(parts) != 2 || !isOperator(parts[1]) {
				return newListParamError("Error: invalid filter expression %q in 'query'", k)
			}
		}
	}
	return nil
}

// ValidateSortBy ensures each sort field targets a known field/relation, so an
// unknown sort column fails with a readable 400 instead of being silently
// dropped or panicking inside the ORM.
func ValidateSortBy(model interface{}, sortby []string) error {
	for _, s := range sortby {
		first := strings.Split(strings.Replace(strings.TrimSpace(s), ".", "__", -1), "__")[0]
		if _, ok := resolveField(model, first); !ok {
			return newListParamError("Error: unknown sort field %q in 'sortby'", first)
		}
	}
	return nil
}

// BuildSortFields converts sortby/order parameters into beego OrderBy clauses,
// validating that 'order' values are asc|desc and that the sizes are consistent.
// All failures are listParamError (HTTP 400).
func BuildSortFields(sortby []string, order []string) ([]string, error) {
	if len(sortby) == 0 {
		if len(order) != 0 {
			return nil, newListParamError("Error: unused 'order' fields")
		}
		return nil, nil
	}

	var sortFields []string
	switch {
	case len(sortby) == len(order):
		for i, v := range sortby {
			clause, err := orderClause(v, order[i])
			if err != nil {
				return nil, err
			}
			sortFields = append(sortFields, clause)
		}
	case len(order) == 1:
		for _, v := range sortby {
			clause, err := orderClause(v, order[0])
			if err != nil {
				return nil, err
			}
			sortFields = append(sortFields, clause)
		}
	default:
		return nil, newListParamError("Error: 'sortby', 'order' sizes mismatch or 'order' size is not 1")
	}
	return sortFields, nil
}

// orderClause builds a single beego OrderBy token ("-field" for desc, "field"
// for asc) from a sort field and its direction.
func orderClause(field, ord string) (string, error) {
	field = strings.TrimSpace(field)
	switch strings.TrimSpace(ord) {
	case "desc":
		return "-" + field, nil
	case "asc":
		return field, nil
	default:
		return "", newListParamError("Error: Invalid order. Must be either [asc|desc]")
	}
}

// applyFilters applies validated query filters to the QuerySeter, mapping "."
// path separators to beego's "__" and coercing isnull values to bool.
func applyFilters(qs orm.QuerySeter, query map[string]string) orm.QuerySeter {
	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}
	return qs
}

// projectFields builds a JSON object containing only the requested columns,
// keyed by canonical Go field name. Because canonical names are validated to be
// real struct fields, FieldByName never returns a zero Value and cannot panic.
func projectFields(v reflect.Value, canonical []string) map[string]interface{} {
	v = reflect.Indirect(v)
	m := make(map[string]interface{}, len(canonical))
	for _, name := range canonical {
		m[name] = v.FieldByName(name).Interface()
	}
	return m
}
