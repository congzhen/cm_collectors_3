package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/datatype"
	"cm_collectors_server/processors"
	"cm_collectors_server/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Resource struct{}

func (Resource) Info(c *gin.Context) {
	resourceId := c.Param("resourceId")
	resourceInfo, err := processors.Resources{DB: access.DB(c)}.Info(resourceId)
	if err := ResError(c, err); err != nil {
		return
	}
	if !access.Get(c).Enabled || access.Get(c).Admin {
		processors.VideoMetadata{}.TriggerForDetail(resourceInfo)
	}
	response.OkWithData(resourceInfo, c)
}

func (Resource) DataList(c *gin.Context) {
	var par datatype.ReqParam_ResourcesList
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	dataList, total, err := processors.Resources{DB: access.DB(c)}.DataList(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	resDataList := datatype.ResDataList{
		DataList: dataList,
		Total:    total,
	}
	response.OkWithData(resDataList, c)
}

func (Resource) FileSizeStats(c *gin.Context) {
	var par datatype.ReqParam_ResourceFileSizeStats
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	stats, err := processors.Resources{DB: access.DB(c)}.FileSizeStats(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(stats, c)
}
func (Resource) DataListCasualView(c *gin.Context) {
	filesBasesId := c.Param("filesBasesId")
	var quantity int
	GetUrlParameter_Param(c, "quantity", &quantity)
	dataList, err := processors.Resources{DB: access.DB(c)}.DataListCasualView(filesBasesId, quantity)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
func (Resource) DataListHistory(c *gin.Context) {
	filesBasesId := c.Param("filesBasesId")
	var quantity int
	GetUrlParameter_Param(c, "quantity", &quantity)
	dataList, err := processors.Resources{DB: access.DB(c)}.DataListHistory(filesBasesId, quantity)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
func (Resource) DataListHot(c *gin.Context) {
	filesBasesId := c.Param("filesBasesId")
	var quantity int
	GetUrlParameter_Param(c, "quantity", &quantity)
	dataList, err := processors.Resources{DB: access.DB(c)}.DataListHot(filesBasesId, quantity)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}

func (Resource) ListIds(c *gin.Context) {
	var par datatype.ReqParam_ResourcesListIds
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	dataList, err := processors.Resources{DB: access.DB(c)}.DataListByIds(par.Ids)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
func (Resource) DataCountByPerformerId(c *gin.Context) {
	filesBasesId := c.Param("filesBasesId")
	performerId := c.Param("performerId")
	count, err := processors.Resources{DB: access.DB(c)}.DataCountByPerformerId(filesBasesId, performerId)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(count, c)

}

func (Resource) SampleImages(c *gin.Context) {
	resourceId := c.Param("resourceId")
	imagePath := c.Query("q")
	dataList, err := processors.Resources{DB: access.DB(c)}.SampleImages(resourceId, imagePath)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
func (Resource) SampleImageData(c *gin.Context) {
	resourceId := c.Param("resourceId")
	imagePath := c.Query("q")
	if imagePath == "" {
		response.FailWithCode(5, c)
		return
	}
	ext, imageBytes, err := processors.Resources{DB: access.DB(c)}.SampleImageBytes(resourceId, imagePath)
	if err := ResError(c, err); err != nil {
		return
	}
	// 设置正确的Content-Type头
	contentType := "application/octet-stream"
	switch ext {
	case ".jpg", ".jpeg":
		contentType = "image/jpeg"
	case ".png":
		contentType = "image/png"
	case ".gif":
		contentType = "image/gif"
	case ".webp":
		contentType = "image/webp"
	case ".bmp":
		contentType = "image/bmp"
	case ".svg":
		contentType = "image/svg+xml"
	}
	c.Header("Content-Type", contentType)
	c.Data(http.StatusOK, contentType, imageBytes)
}

func (Resource) CreateResource(c *gin.Context) {
	var par datatype.ReqParam_Resource
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	info, err := processors.Resources{DB: access.DB(c)}.CreateResource(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Resource) UpdateResource(c *gin.Context) {
	var par datatype.ReqParam_Resource
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	// 兼容旧客户端：未提交 dramaSeries 表示不修改分集；
	// 明确提交空数组时切片非 nil，表示清空全部分集。
	info, err := processors.Resources{DB: access.DB(c)}.UpdateResource(&par, par.DramaSeries != nil)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Resource) UpdateResourcePerformer(c *gin.Context) {
	var par datatype.ReqParam_ResourcePerformer
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	info, err := processors.Resources{DB: access.DB(c)}.UpdateResourcePerformer(par.ResourceID, par.Performers)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Resource) UpdateResourceTag(c *gin.Context) {
	var par datatype.ReqParam_ResourceTag
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	info, err := processors.Resources{DB: access.DB(c)}.UpdateResourceTag(par.ResourceID, par.Tags)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Resource) BatchSetPerformer(c *gin.Context) {
	var par datatype.ReqParam_BatchSetPerformer
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Resources{DB: access.DB(c)}.BatchSetPerformer(par.ResourceIDS, par.PerformersIds)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Resource) BatchSetTag(c *gin.Context) {
	var par datatype.ReqParam_BatchSetTag
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Resources{DB: access.DB(c)}.BatchSetTag(par.Mode, par.ResourceIDS, par.Tags)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Resource) BatchSetStars(c *gin.Context) {
	var par datatype.ReqParam_BatchSetStars
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Resources{DB: access.DB(c)}.BatchSetStars(par.ResourceIDS, par.Stars)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Resource) PinToTop(c *gin.Context) {
	var par datatype.ReqParam_ResourcePinToTop
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Resources{DB: access.DB(c)}.PinToTop(par.ID, par.PinToTopStatus)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Resource) SwapAddTime(c *gin.Context) {
	var par datatype.ReqParam_ResourceSwapAddTime
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Resources{DB: access.DB(c)}.SwapAddTime(par.ResourceID, par.OtherResourceID)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Resource) ListDeletedResource(c *gin.Context) {
	idsStr := c.Query("filesBasesIds")
	filesBasesIds := []string{}
	if idsStr != "" {
		filesBasesIds = strings.Split(idsStr, ",")
	}
	list, err := processors.Resources{DB: access.DB(c)}.DataListDeletedResource(filesBasesIds)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(list, c)
}
func (Resource) DeleteResource(c *gin.Context) {
	resourceId := c.Param("resourceId")
	err := processors.Resources{DB: access.DB(c)}.DeleteResource(resourceId)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

type ResourceDramaSeries struct{}

func (ResourceDramaSeries) Info(c *gin.Context) {
	id := c.Param("dramaSeriesId")

	info, err := processors.ResourcesDramaSeries{}.Info(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}

func (ResourceDramaSeries) SearchPath(c *gin.Context) {
	var par datatype.ReqParam_ResourceDramaSeries_SearchPath
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	dataList, err := processors.ResourcesDramaSeries{}.SearchPath(par.FilesBasesIds, par.SearchPath)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}

func (ResourceDramaSeries) ReplacePath(c *gin.Context) {
	var par datatype.ReqParam_ResourceDramaSeries_ReplacePath
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	dataList, err := processors.ResourcesDramaSeries{}.ReplacePath(par.FilesBasesIds, par.SearchPath, par.ReplacePath)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
