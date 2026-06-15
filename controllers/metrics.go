package controllers

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/nigi4/fish-farm/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
)

// MetricsController operations for Metrics
type MetricsController struct {
	beego.Controller
}

// URLMapping ...
func (c *MetricsController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// Post ...
// @Title Post
// @Description create Metrics
// @Param	body		body 	models.Metrics	true		"body for Metrics content"
// @Success 201 {int} models.Metrics
// @Failure 403 body is empty
// @router / [post]
func (c *MetricsController) Post() {
	var v models.Metrics
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if _, err := models.AddMetrics(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = v
		} else {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = err.Error()
			logs.Error(err)
		}
	} else {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = err.Error()
		logs.Error(err)
	}
	c.ServeJSON()
}

// GetOne ...
// @Title Get One
// @Description get Metrics by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.Metrics
// @Failure 403 :id is empty
// @router /:id [get]
func (c *MetricsController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v, err := models.GetMetricsById(id)
	if err != nil {
		c.Ctx.Output.SetStatus(404)
		c.Data["json"] = err.Error()
	} else {
		c.Data["json"] = v
	}
	c.ServeJSON()
}

// GetAll ...
// @Title Get All
// @Description get Metrics
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.Metrics
// @Failure 403
// @router / [get]
func (c *MetricsController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = -1
	var offset int64

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit: 10 (default is 10)
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	// offset: 0 (default is 0)
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Ctx.Output.SetStatus(400)
				c.Data["json"] = "Error: invalid query key/value pair"
				c.ServeJSON()
				return
			}
			k, v := kv[0], kv[1]
			query[k] = v
		}
	}

	l, err := models.GetAllMetrics(query, fields, sortby, order, offset, limit)
	if err != nil {
		if models.IsListParamError(err) {
			c.Ctx.Output.SetStatus(400)
		} else {
			c.Ctx.Output.SetStatus(500)
		}
		c.Data["json"] = err.Error()
	} else {
		c.Data["json"] = l
	}
	c.ServeJSON()
}

// Put ...
// @Title Put
// @Description update the Metrics
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.Metrics	true		"body for Metrics content"
// @Success 200 {object} models.Metrics
// @Failure 403 :id is not int
// @router /:id [put]
func (c *MetricsController) Put() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v := models.Metrics{Id: id}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if err := models.UpdateMetricsById(&v); err == nil {
			c.Data["json"] = "OK"
		} else {
			c.Ctx.Output.SetStatus(404)
			c.Data["json"] = err.Error()
		}
	} else {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = err.Error()
		logs.Error(err)
	}
	c.ServeJSON()
}

// Delete ...
// @Title Delete
// @Description delete the Metrics
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 403 id is empty
// @router /:id [delete]
func (c *MetricsController) Delete() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	if err := models.DeleteMetrics(id); err == nil {
		c.Data["json"] = "OK"
	} else {
		c.Ctx.Output.SetStatus(404)
		c.Data["json"] = err.Error()
	}
	c.ServeJSON()
}
