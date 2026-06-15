package models

import (
	"fmt"
	"strings"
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
	// Validate parameters against field whitelist
	if len(fields) > 0 {
		if err := ValidateFields(fields, ConditionsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateSortbyOrder(sortby, order); err != nil {
		return nil, err
	}
	if len(sortby) > 0 {
		if err := ValidateSortbyFields(sortby, ConditionsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateQueryFields(query, ConditionsFields); err != nil {
		return nil, err
	}

	o := orm.NewOrm()
	qs := o.QueryTable("Conditions").RelatedSel("MetricId")

	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	sortFields, err := BuildOrderFields(sortby, order, ConditionsFields)
	if err != nil {
		return nil, err
	}

	var l []Conditions
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			ml = ExtractFields(l, fields, ConditionsFields)
		}
		return ml, nil
	}
	return nil, err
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
