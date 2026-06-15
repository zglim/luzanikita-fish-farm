package models

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"crypto/md5"
	"encoding/hex"
	
	"github.com/astaxie/beego/orm"
)

type Users struct {
	Id         int    `orm:"column(id);auto"`
	Email      string `orm:"column(email)"`
	Password   string `orm:"column(password)"`
	FirstName  string `orm:"column(first_name)"`
	SecondName string `orm:"column(second_name);null"`
	Phone      string `orm:"column(phone);null"`
}

type Credits struct {
	Email      string
	Password   string
}

// UserResponse is the outward-facing representation of a user. It deliberately
// omits the Password field so that no read endpoint ever leaks the stored
// password hash. All user read paths (GetAll, GetOne, Post, Login) must go
// through this single shape so the API never exposes credentials.
type UserResponse struct {
	Id         int    `json:"Id"`
	Email      string `json:"Email"`
	FirstName  string `json:"FirstName"`
	SecondName string `json:"SecondName"`
	Phone      string `json:"Phone"`
}

func (t *Users) TableName() string {
	return "users"
}

// ToResponse converts a Users record into its password-free response shape.
func (t *Users) ToResponse() UserResponse {
	return UserResponse{
		Id:         t.Id,
		Email:      t.Email,
		FirstName:  t.FirstName,
		SecondName: t.SecondName,
		Phone:      t.Phone,
	}
}

// ToUserResponseList sanitizes a heterogeneous list returned by GetAllUsers so
// that the password is never sent to clients. Full records are mapped to
// UserResponse; field-limited maps simply have any password key removed. This
// is the single chokepoint for list responses, so the read shape only has to be
// maintained in one place.
func ToUserResponseList(ml []interface{}) []interface{} {
	out := make([]interface{}, 0, len(ml))
	for _, item := range ml {
		switch v := item.(type) {
		case Users:
			out = append(out, v.ToResponse())
		case *Users:
			out = append(out, v.ToResponse())
		case map[string]interface{}:
			delete(v, "Password")
			delete(v, "password")
			out = append(out, v)
		default:
			out = append(out, v)
		}
	}
	return out
}

func init() {
	orm.RegisterModel(new(Users))
}

// HashPassword is the single place where a plaintext password is turned into
// its stored form. Every chain (create, login, update) must hash through this
// function so the hashing rule never diverges between call sites.
func HashPassword(plain string) string {
	hash := md5.Sum([]byte(plain))
	return hex.EncodeToString(hash[:])
}

// ResolveUpdatedPassword decides what the password column should become on an
// update. An empty submitted value means the caller did not provide a new
// plaintext password, so the existing stored hash is preserved untouched.
// A non-empty value is treated as a brand new plaintext password and hashed.
// This guarantees we never (a) hash an already-hashed value a second time, nor
// (b) overwrite a usable password with an empty/zero value.
func ResolveUpdatedPassword(submitted, existing string) string {
	if submitted == "" {
		return existing
	}
	return HashPassword(submitted)
}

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
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {

			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, nil
	}
	return nil, err
}

func UpdateUsersById(m *Users) (err error) {
	o := orm.NewOrm()
	v := Users{Id: m.Id}

	if err = o.Read(&v); err == nil {
		// Only touch the password when the caller submitted a new plaintext
		// password. Otherwise keep the hash already stored in the database so
		// an update that only changes profile fields cannot break login.
		m.Password = ResolveUpdatedPassword(m.Password, v.Password)

		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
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
