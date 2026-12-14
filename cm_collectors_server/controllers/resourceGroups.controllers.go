package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/models"
	"cm_collectors_server/response"
	"github.com/gin-gonic/gin"
)

type ResourceGroups struct{}
type resourceGroupMutation struct {
	Name         *string  `json:"name"`
	Version      string   `json:"version" binding:"max=20"`
	FilesBasesID string   `json:"filesBasesId" binding:"required,max=20"`
	GroupID      string   `json:"groupId" binding:"max=20"`
	ResourceIDs  []string `json:"resourceIds" binding:"max=1000,dive,required,max=20"`
}

func (ResourceGroups) Info(c *gin.Context) {
	data, err := (models.ResourceGroups{}).Info(access.DB(c), c.Param("filesBasesId"), c.Param("groupId"))
	if ResError(c, err) != nil {
		return
	}
	response.OkWithData(data, c)
}
func (ResourceGroups) Summaries(c *gin.Context) {
	var par struct {
		FilesBasesID string   `json:"filesBasesId" binding:"required,max=20"`
		GroupIDs     []string `json:"groupIds" binding:"max=1000,dive,required,max=20"`
		Search       string   `json:"search" binding:"max=200"`
		Page         int      `json:"page"`
		Limit        int      `json:"limit"`
	}
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	data, total, err := (models.ResourceGroups{}).Summaries(access.DB(c), par.FilesBasesID, par.GroupIDs, par.Search, par.Page, par.Limit)
	if ResError(c, err) != nil {
		return
	}
	response.OkWithData(gin.H{"dataList": data, "total": total}, c)
}
func (ResourceGroups) Mutate(c *gin.Context) {
	var par resourceGroupMutation
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	var err error
	id := par.GroupID
	switch c.Param("action") {
	case "rename":
		if par.Name == nil {
			c.AbortWithStatus(400)
			return
		}
		name, err := (models.ResourceGroups{}).Rename(access.DB(c), par.FilesBasesID, id, *par.Name, par.Version)
		if ResError(c, err) == nil {
			response.OkWithData(name, c)
		}
		return
	case "create":
		id, err = (models.ResourceGroups{}).Create(access.DB(c), par.FilesBasesID, par.ResourceIDs)
	case "add":
		err = (models.ResourceGroups{}).Add(access.DB(c), par.FilesBasesID, id, par.ResourceIDs)
	case "remove":
		err = (models.ResourceGroups{}).Remove(access.DB(c), par.FilesBasesID, id, par.ResourceIDs)
	case "reorder":
		err = (models.ResourceGroups{}).Reorder(access.DB(c), par.FilesBasesID, id, par.ResourceIDs)
	case "dissolve":
		err = (models.ResourceGroups{}).Dissolve(access.DB(c), par.FilesBasesID, id)
	default:
		c.AbortWithStatus(404)
		return
	}
	if ResError(c, err) != nil {
		return
	}
	response.OkWithData(gin.H{"id": id}, c)
}
func (ResourceGroups) Names(c *gin.Context) {
	var par struct {
		FilesBasesID string   `json:"filesBasesId" binding:"required,max=20"`
		GroupIDs     []string `json:"groupIds" binding:"required,min=1,max=1000,dive,required,max=20"`
	}
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	names, err := (models.ResourceGroups{}).Names(access.DB(c), par.FilesBasesID, par.GroupIDs)
	if ResError(c, err) == nil {
		response.OkWithData(names, c)
	}
}
func (ResourceGroups) SetDisplay(c *gin.Context) {
	var par struct {
		FilesBasesID string `json:"filesBasesId" binding:"required,max=20"`
		Enabled      *bool  `json:"enabled" binding:"required"`
	}
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	if err := models.SetResourceGroupDisplay(access.DB(c), par.FilesBasesID, *par.Enabled); ResError(c, err) != nil {
		return
	}
	response.OkWithData(true, c)
}
