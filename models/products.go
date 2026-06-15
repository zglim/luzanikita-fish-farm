package models

import (
	"fmt"
	"reflect"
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
	defer func() {
		if r := recover(); r != nil {
			ml, err = nil, recoveredListError(r)
		}
	}()

	model := new(Products)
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

	var l []Products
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
