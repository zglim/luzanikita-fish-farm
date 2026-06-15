// @APIVersion 1.0.0
// @Title beego Test API
// @Description beego has a very cool tools to autogenerate documents for your API
// @Contact astaxie@gmail.com
// @TermsOfServiceUrl http://beego.me/
// @License Apache 2.0
// @LicenseUrl http://www.apache.org/licenses/LICENSE-2.0.html
package controllers

import (
	"encoding/json"

	"github.com/nigi4/fish-farm/models"

	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
)

type LoginController struct {
	beego.Controller
}

// URLMapping ...
func (c *LoginController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("Get", c.Get)
}

// Post ...
// @Title Post
// @Description Login
// @Param	body		body 	models.Credits	true		"body for Credits content"
// @Success 201 {object} models.UserResponse
// @Failure 403 body is empty
// @router / [post]
func (c *LoginController) Post() {
	var v models.Credits
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		user, err := CheckLogin(v.Email, v.Password)
		if err != nil {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = err.Error()
			logs.Error(err)
		}
		if user == nil {
			c.Ctx.Output.SetStatus(404)
			c.Data["json"] = "Wrong email or password."
		} else {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = models.ToUserResponse(user)
		}
	} else {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = err.Error()
		logs.Error(err)
	}
	c.ServeJSON()
}

// Get ...
// @Title Get
// @Description get UserId from Session
// @Success 200 {int}
// @Failure 403
// @router / [get]
func (c *LoginController) Get() {
	userId := c.GetSession("userId")
	if userId == nil {
		c.Ctx.Output.SetStatus(401)
		c.Data["json"] = "Not authorized."
	} else {
		c.Data["json"] = userId
	}
	c.ServeJSON()
}

// CheckLogin verifies credentials against raw password hashes in the database.
// It uses GetAllUsersRaw (not GetAllUsers) because the latter now strips the
// password field from API responses for safety.
func CheckLogin(email, password string) (*models.Users, error) {
	var query = make(map[string]string)
	var limit int64 = -1
	var offset int64

	passwordHash := models.HashPassword(password)

	users, err := models.GetAllUsersRaw(query, nil, nil, nil, offset, limit)
	if err != nil {
		return nil, err
	}
	for i := range users {
		if users[i].Email == email && users[i].Password == passwordHash {
			return &users[i], nil
		}
	}
	return nil, nil
}
