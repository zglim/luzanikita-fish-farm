package models

import (
	"fmt"
	"strings"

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
	// Validate parameters against field whitelist
	if len(fields) > 0 {
		if err := ValidateFields(fields, MetricsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateSortbyOrder(sortby, order); err != nil {
		return nil, err
	}
	if len(sortby) > 0 {
		if err := ValidateSortbyFields(sortby, MetricsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateQueryFields(query, MetricsFields); err != nil {
		return nil, err
	}

	o := orm.NewOrm()
	qs := o.QueryTable(new(Metrics))

	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	sortFields, err := BuildOrderFields(sortby, order, MetricsFields)
	if err != nil {
		return nil, err
	}

	var l []Metrics
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			ml = ExtractFields(l, fields, MetricsFields)
		}
		return ml, nil
	}
	return nil, err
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
