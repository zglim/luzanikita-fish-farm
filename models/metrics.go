package models

import (
	"fmt"
	"reflect"

	"github.com/astaxie/beego/orm"
)

type Metrics struct {
	Id          int    `orm:"column(id);auto"`
	Name        string `orm:"column(name)"`
	Description string `orm:"column(description);null"`
}

func (t *Metrics) TableName() string {
	return "metrics"
}

func init() {
	orm.RegisterModel(new(Metrics))
}

func AddMetrics(m *Metrics) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

func GetMetricsById(id int) (v *Metrics, err error) {
	o := orm.NewOrm()
	v = &Metrics{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllMetrics(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			ml, err = nil, recoveredListError(r)
		}
	}()

	model := new(Metrics)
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

	qs := orm.NewOrm().QueryTable(model)
	qs = applyFilters(qs, query)
	qs = qs.OrderBy(sortFields...)

	var l []Metrics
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

func UpdateMetricsById(m *Metrics) (err error) {
	o := orm.NewOrm()
	v := Metrics{Id: m.Id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeleteMetrics(id int) (err error) {
	o := orm.NewOrm()
	v := Metrics{Id: id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Metrics{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
