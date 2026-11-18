package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/datatype"
	"cm_collectors_server/processors"
	"cm_collectors_server/response"

	"github.com/gin-gonic/gin"
)

type FilesBases struct{}

func (FilesBases) InfoDetails(c *gin.Context) {
	id := c.Param("id")
	info, err := processors.FilesBases{DB: access.DB(c)}.InfoDetailsById(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}

func (FilesBases) SetFilesBases(c *gin.Context) {
	var par datatype.ReqParam_SetFilesBases
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.FilesBases{DB: access.DB(c)}.SetFilesBases(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (FilesBases) Create(c *gin.Context) {
	var par datatype.ReqParam_CreateFilesBases
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	id, err := processors.FilesBases{DB: access.DB(c)}.Create(par.Name, par.MainPerformerBasesId, par.RelatedPerformerBasesIds, par.FollowModules...)
	if err := ResError(c, err); err != nil {
		return
	}
	info, err := processors.FilesBases{DB: access.DB(c)}.InfoById(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}

// Delete 真实删除文件库。
// 这里的删除不是“禁用”文件库，而是删除文件库主记录及其空库时才允许清理的关联配置。
// 是否允许删除由 processors.FilesBases.DeleteByID 统一判断，控制器只负责取路由参数和返回响应。
func (FilesBases) Delete(c *gin.Context) {
	id := c.Param("id")
	err := processors.FilesBases{DB: access.DB(c)}.DeleteByID(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (FilesBases) Sort(c *gin.Context) {
	var par datatype.ReqParam_FilesBasesSort
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.FilesBases{DB: access.DB(c)}.Sort(par.SortData)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (FilesBases) Config(c *gin.Context) {
	id := c.Param("id")
	configType := c.Param("configType")
	configStr, err := processors.FilesBases{DB: access.DB(c)}.ConfigById(id, configType)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(configStr, c)
}
func (FilesBases) SetConfig_FilesBases(c *gin.Context) {
	var par datatype.ReqParam_FilesBasesSetConfig
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.FilesBases{DB: access.DB(c)}.SetConfigById(par.ID, par.Config, "filesBases")
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
