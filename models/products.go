package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/astaxie/beego/orm"
)

type Products struct {
	Id          int       `orm:"column(id);auto"`
	FarmId      *Farms    `orm:"column(farm_id);rel(fk)"`
	PlanId      *Plans    `orm:"column(plan_id);rel(fk)"`
	Name        string    `orm:"column(name)"`
	Description string    `orm:"column(description);null"`
	Quantity    float64   `orm:"column(quantity)"`
	Price       float64   `orm:"column(price)"`
	Date        time.Time `orm:"column(date);type(timestamp without time zone)"`
}

func (t *Products) TableName() string {
	return "products"
}

func init() {
	orm.RegisterModel(new(Products))
}

func AddProducts(m *Products) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

func GetProductsById(id int) (v *Products, err error) {
	o := orm.NewOrm()
	v = &Products{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllProducts(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	// Validate parameters against field whitelist
	if len(fields) > 0 {
		if err := ValidateFields(fields, ProductsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateSortbyOrder(sortby, order); err != nil {
		return nil, err
	}
	if len(sortby) > 0 {
		if err := ValidateSortbyFields(sortby, ProductsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateQueryFields(query, ProductsFields); err != nil {
		return nil, err
	}

	o := orm.NewOrm()
	qs := o.QueryTable(new(Products))

	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	sortFields, err := BuildOrderFields(sortby, order, ProductsFields)
	if err != nil {
		return nil, err
	}

	var l []Products
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			ml = ExtractFields(l, fields, ProductsFields)
		}
		return ml, nil
	}
	return nil, err
}

func UpdateProductsById(m *Products) (err error) {
	o := orm.NewOrm()
	v := Products{Id: m.Id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeleteProducts(id int) (err error) {
	o := orm.NewOrm()
	v := Products{Id: id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Products{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
