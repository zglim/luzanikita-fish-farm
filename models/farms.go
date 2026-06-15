package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/astaxie/beego/orm"
)

type Farms struct {
	Id           int       `orm:"column(id);auto"`
	UserId       *Users    `orm:"column(user_id);rel(fk)"`
	Name         string    `orm:"column(name)"`
	Description  string    `orm:"column(description);null"`
	CreationDate time.Time `orm:"column(creation_date);type(timestamp without time zone)"`
}

func (t *Farms) TableName() string {
	return "farms"
}

func init() {
	orm.RegisterModel(new(Farms))
}

func AddFarms(m *Farms) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

func GetFarmsById(id int) (v *Farms, err error) {
	o := orm.NewOrm()
	v = &Farms{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

func GetAllFarms(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, err error) {
	// Validate parameters against field whitelist
	if len(fields) > 0 {
		if err := ValidateFields(fields, FarmsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateSortbyOrder(sortby, order); err != nil {
		return nil, err
	}
	if len(sortby) > 0 {
		if err := ValidateSortbyFields(sortby, FarmsFields); err != nil {
			return nil, err
		}
	}
	if err := ValidateQueryFields(query, FarmsFields); err != nil {
		return nil, err
	}

	o := orm.NewOrm()
	qs := o.QueryTable(new(Farms))

	for k, v := range query {
		k = strings.Replace(k, ".", "__", -1)
		if strings.Contains(k, "isnull") {
			qs = qs.Filter(k, (v == "true" || v == "1"))
		} else {
			qs = qs.Filter(k, v)
		}
	}

	sortFields, err := BuildOrderFields(sortby, order, FarmsFields)
	if err != nil {
		return nil, err
	}

	var l []Farms
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			ml = ExtractFields(l, fields, FarmsFields)
		}
		return ml, nil
	}
	return nil, err
}

func UpdateFarmsById(m *Farms) (err error) {
	o := orm.NewOrm()
	v := Farms{Id: m.Id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

func DeleteFarms(id int) (err error) {
	o := orm.NewOrm()
	v := Farms{Id: id}

	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Farms{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
