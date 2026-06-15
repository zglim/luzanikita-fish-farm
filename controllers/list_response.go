package controllers

import (
	"github.com/nigi4/fish-farm/models"

	"github.com/astaxie/beego"
)

// respondList serializes a list-endpoint result, mapping the error to the right
// HTTP status. Invalid client list parameters (unknown fields/filters/sort, bad
// order) surface from the model layer as models.IsListParamError and become a
// readable 400; anything else is a genuine server failure and becomes 500.
//
// Without this, the per-resource handlers assigned the error to the JSON body
// without setting a status, so invalid parameters were returned with HTTP 200.
// Centralizing it keeps all six resource list endpoints behaving identically.
func respondList(c *beego.Controller, l []interface{}, err error) {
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
