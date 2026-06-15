package models

import (
	"fmt"
	"reflect"

	"github.com/astaxie/beego/orm"
)

type Plans struct {
	Id          int    `orm:"column(id);auto"`
	UserId      *Users `orm:"column(user_id);rel(fk)"`
	Name        string `orm:"column(name)"`
	Description string `orm:"column(description);null"`
}

func (t *Plans) TableName() string {
	return "plans"
}

func init() {
	orm.RegisterModel(new(Plans))
}

func AddPlans(m *Plans) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

func GetPlansById(id int) (v *Plans, err error) {
	o := orm.NewOrm()
	v = &Plans{Id: id}
	if err = o.Read(v); err == nil {
		user, _ := GetUsersById(v.UserId.Id)
		v.UserId = user
		return v, nil
	}
	return nil, err
}

func GetAllPlans(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			ml, err = nil, recoveredListError(r)
		}
	}()

	model := new(Plans)
	canonical, err := ResolveListFields(model, fields)
	if err != nil {
		return nil, err
	}
	if err = ValidateQuery(model, query); err != nil {
		return nil, err
	}
	if err = ValidateSortBy(model, sortby); err != nil {
		return nil, err
	}
	sortFields, err := BuildSortFields(sortby, order)
	if err != nil {
		return nil, err
	}

	qs := orm.NewOrm().QueryTable(model).RelatedSel("UserId")
	qs = applyFilters(qs, query)
	qs = qs.OrderBy(sortFields...)

	var l []Plans
	if _, err = qs.Limit(limit, offset).All(&l, canonical...); err != nil {
		return nil, err
	}
	if len(canonical) == 0 {
		for _, v := range l {
			ml = append(ml, v)
		}
		return ml, nil
	}
	for _, v := range l {
		ml = append(ml, projectFields(reflect.ValueOf(v), canonical))
	}
	return ml, nil
}

func UpdatePlansById(m *Plans) (err error) {
	o := orm.NewOrm()
	v := Plans{Id: m.Id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeletePlans(id int) (err error) {
	o := orm.NewOrm()
	v := Plans{Id: id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Plans{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
