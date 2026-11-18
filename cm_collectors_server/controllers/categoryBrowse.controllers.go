package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/models"
	"cm_collectors_server/processors"
	"cm_collectors_server/response"
	"github.com/gin-gonic/gin"
)

type CategoryBrowse struct{}

func (CategoryBrowse) Summaries(c *gin.Context) {
	var par models.CategoryBrowseRequest
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	data, err := (models.CategoryBrowse{}).Summaries(access.DB(c), par)
	if ResError(c, err) != nil {
		return
	}
	response.OkWithData(data, c)
}
func (CategoryBrowse) Members(c *gin.Context) {
	var par models.CategoryBrowseRequest
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	data, total, err := (models.CategoryBrowse{}).Members(access.DB(c), par)
	if ResError(c, err) != nil {
		return
	}
	if !access.Get(c).Enabled || access.Get(c).Admin {
		processors.VideoMetadata{}.TriggerForResources(data)
	}
	response.OkWithData(gin.H{"dataList": data, "total": total}, c)
}
func (CategoryBrowse) Settings(c *gin.Context) {
	var par struct {
		FilesBasesID string `json:"filesBasesId" binding:"required,max=20"`
		models.CategoryBrowseSettings
	}
	if ParameterHandleShouldBindJSON(c, &par) != nil {
		return
	}
	if ResError(c, models.SetCategoryBrowseSettings(access.DB(c), par.FilesBasesID, par.CategoryBrowseSettings)) != nil {
		return
	}
	response.OkWithData(true, c)
}
