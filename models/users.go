package models

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/astaxie/beego/orm"
)

// Users is the database model for user accounts.
type Users struct {
	Id         int    `orm:"column(id);auto"`
	Email      string `orm:"column(email)"`
	Password   string `orm:"column(password)"`
	FirstName  string `orm:"column(first_name)"`
	SecondName string `orm:"column(second_name);null"`
	Phone      string `orm:"column(phone);null"`
}

// UserResponse is the public-facing representation of a user.
// Password is intentionally omitted so it is never leaked to clients.
type UserResponse struct {
	Id         int    `json:"Id"`
	Email      string `json:"Email"`
	FirstName  string `json:"FirstName"`
	SecondName string `json:"SecondName"`
	Phone      string `json:"Phone"`
}

// Credits is used by the login endpoint to receive email + plaintext password.
type Credits struct {
	Email    string
	Password string
}

// HashPassword returns the MD5 hex digest of a plaintext password.
func HashPassword(plaintext string) string {
	h := md5.Sum([]byte(plaintext))
	return hex.EncodeToString(h[:])
}

// isMD5Hex reports whether s looks like an existing MD5 hash (32 lowercase hex chars).
func isMD5Hex(s string) bool {
	if len(s) != 32 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// ToUserResponse converts a Users model to a safe, password-free response.
func ToUserResponse(u *Users) *UserResponse {
	return &UserResponse{
		Id:         u.Id,
		Email:      u.Email,
		FirstName:  u.FirstName,
		SecondName: u.SecondName,
		Phone:      u.Phone,
	}
}

// ToUserResponseList converts a slice of Users models to response objects.
func ToUserResponseList(users []Users) []interface{} {
	out := make([]interface{}, len(users))
	for i := range users {
		out[i] = ToUserResponse(&users[i])
	}
	return out
}

func (t *Users) TableName() string {
	return "users"
}

func init() {
	orm.RegisterModel(new(Users))
}

// AddUsers hashes the plaintext password and inserts a new user.
func AddUsers(m *Users) (id int64, err error) {
	m.Password = HashPassword(m.Password)

	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

func GetUsersById(id int) (v *Users, err error) {
	o := orm.NewOrm()
	v = &Users{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllUsers(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Users))

	for k, v := range query {

		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	var sortFields []string
	if len(sortby) != 0 {
		if len(sortby) == len(order) {

			for i, v := range sortby {
				orderby := ""
				if order[i] == "desc" {
					orderby = "-" + v
				} else if order[i] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
			qs = qs.OrderBy(sortFields...)
		} else if len(sortby) != len(order) && len(order) == 1 {

			for _, v := range sortby {
				orderby := ""
				if order[0] == "desc" {
					orderby = "-" + v
				} else if order[0] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
		} else if len(sortby) != len(order) && len(order) != 1 {
			return nil, errors.New("Error: 'sortby', 'order' sizes mismatch or 'order' size is not 1")
		}
	} else {
		if len(order) != 0 {
			return nil, errors.New("Error: unused 'order' fields")
		}
	}

	var l []Users
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l, fields...); err == nil {
		if len(fields) == 0 {
			// Return password-stripped responses by default.
			for i := range l {
				ml = append(ml, ToUserResponse(&l[i]))
			}
		} else {

			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					// Never expose the Password field, even when explicitly requested.
					if fname == "Password" {
						continue
					}
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, nil
	}
	return nil, err
}

// GetAllUsersRaw returns raw Users models including password hashes.
// This is intended ONLY for internal use (e.g. login verification)
// and must NEVER be exposed to API responses.
func GetAllUsersRaw(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) ([]Users, error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Users))

	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	var sortFields []string
	if len(sortby) != 0 {
		if len(sortby) == len(order) {
			for i, v := range sortby {
				orderby := ""
				if order[i] == "desc" {
					orderby = "-" + v
				} else if order[i] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
			qs = qs.OrderBy(sortFields...)
		} else if len(sortby) != len(order) && len(order) == 1 {
			for _, v := range sortby {
				orderby := ""
				if order[0] == "desc" {
					orderby = "-" + v
				} else if order[0] == "asc" {
					orderby = v
				} else {
					return nil, errors.New("Error: Invalid order. Must be either [asc|desc]")
				}
				sortFields = append(sortFields, orderby)
			}
		} else if len(sortby) != len(order) && len(order) != 1 {
			return nil, errors.New("Error: 'sortby', 'order' sizes mismatch or 'order' size is not 1")
		}
	} else {
		if len(order) != 0 {
			return nil, errors.New("Error: unused 'order' fields")
		}
	}

	var l []Users
	qs = qs.OrderBy(sortFields...)
	if _, err := qs.Limit(limit, offset).All(&l, fields...); err == nil {
		return l, nil
	} else {
		return nil, err
	}
}

// UpdateUsersById updates a user record.
//
// Password handling rules:
//   - If Password is empty: the existing password in the database is preserved.
//   - If Password is already an MD5 hex digest (32 lowercase hex chars): it is
//     treated as an already-hashed value and stored as-is. This covers the case
//     where a client round-trips a full user object (although the GET response
//     no longer includes the password, this guards against legacy callers).
//   - Otherwise: the value is treated as a new plaintext password and hashed
//     before storage.
func UpdateUsersById(m *Users) (err error) {
	o := orm.NewOrm()
	existing := Users{Id: m.Id}
	if err = o.Read(&existing); err != nil {
		return err
	}

	switch {
	case m.Password == "":
		// No password submitted — preserve the stored hash.
		m.Password = existing.Password
	case isMD5Hex(m.Password):
		// Already a hash — store as-is without double-hashing.
		// no-op: m.Password stays as-is
	default:
		// New plaintext password — hash it.
		m.Password = HashPassword(m.Password)
	}

	var num int64
	if num, err = o.Update(m); err == nil {
		fmt.Println("Number of records updated in database:", num)
	}
	return
}

func DeleteUsers(id int) (err error) {
	o := orm.NewOrm()
	v := Users{Id: id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Users{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
