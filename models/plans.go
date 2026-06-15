package models

import (
	"fmt"
	"strings"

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
	// Validate parameters against field whitelist
	if len(fields) > 0 {
		if err := ValidateFields(fields, PlansFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateSortbyOrder(sortby, order); err != nil {
		return nil, err
	}
	if len(sortby) > 0 {
		if err := ValidateSortbyFields(sortby, PlansFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateQueryFields(query, PlansFields); err != nil {
		return nil, err
	}

	o := orm.NewOrm()
	qs := o.QueryTable(new(Plans)).RelatedSel("UserId")

	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	sortFields, err := BuildOrderFields(sortby, order, PlansFields)
	if err != nil {
		return nil, err
	}

	var l []Plans
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			ml = ExtractFields(l, fields, PlansFields)
		}
		return ml, nil
	}
	return nil, err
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
