package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/astaxie/beego/orm"
)

type Conditions struct {
	Id       int       `orm:"column(id);auto"`
	FarmId   *Farms    `orm:"column(farm_id);rel(fk)"`
	MetricId *Metrics  `orm:"column(metric_id);rel(fk)"`
	Value    float64   `orm:"column(value);null"`
	Date     time.Time `orm:"column(date);type(timestamp without time zone)"`
}

func (t *Conditions) TableName() string {
	return "conditions"
}

func init() {
	orm.RegisterModel(new(Conditions))
}

func AddConditions(m *Conditions) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

func GetConditionsById(id int) (v *Conditions, err error) {
	o := orm.NewOrm()
	v = &Conditions{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllConditions(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			ml, err = nil, recoveredListError(r)
		}
	}()

	model := new(Conditions)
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

	qs := orm.NewOrm().QueryTable("Conditions").RelatedSel("MetricId")
	qs = applyFilters(qs, query)
	qs = qs.OrderBy(sortFields...)

	var l []Conditions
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

func UpdateConditionsById(m *Conditions) (err error) {
	o := orm.NewOrm()
	v := Conditions{Id: m.Id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeleteConditions(id int) (err error) {
	o := orm.NewOrm()
	v := Conditions{Id: id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Conditions{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
