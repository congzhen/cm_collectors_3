package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/datatype"
	"cm_collectors_server/models"
	"cm_collectors_server/processors"
	"cm_collectors_server/response"
	"strings"

	"github.com/gin-gonic/gin"
)

type Performer struct{}

func (Performer) Info(c *gin.Context) {
	id := c.Param("id")
	info, err := processors.Performer{DB: access.DB(c)}.InfoByID(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Performer) BasicList(c *gin.Context) {
	var par datatype.ReqParam_PerformersList
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	dataList, err := processors.Performer{DB: access.DB(c)}.BasicList(par.PerformerBasesIds, par.CareerPerformer, par.CareerDirector)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
func (Performer) DataListByIds(c *gin.Context) {
	idsStr := c.Param("ids")
	if idsStr == "" {
		response.OkWithData([]any{}, c)
	}
	ids := strings.Split(idsStr, ",")
	if len(ids) == 0 {
		response.OkWithData([]any{}, c)
	}
	dataList, err := processors.Performer{DB: access.DB(c)}.DataListByIds(ids, true)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}
func (Performer) DataList(c *gin.Context) {
	performerBasesId := c.Param("performerBasesId")
	var fetchCount bool
	var page int
	var limit int
	GetUrlParameter_Param(c, "fetchCount", &fetchCount)
	GetUrlParameter_Param(c, "page", &page)
	GetUrlParameter_Param(c, "limit", &limit)
	search := strings.TrimSpace(c.Query("search"))
	star := c.Query("star")
	cup := c.Query("cup")
	charIndex := c.Query("charIndex")
	sortMode := c.Query("sort")
	// countFilesBasesId 只影响 resourceCount 的统计范围，不影响演员列表本身。
	// 例如同一个演员集被多个文件库关联时，前端可传当前 filesBasesId，让角标只显示当前文件库资源数。
	countFilesBasesId := c.Query("countFilesBasesId")
	tagIDs := make([]string, 0)
	tagIDSet := make(map[string]struct{})
	if value := strings.TrimSpace(c.Query("tagIds")); value != "" {
		for _, id := range strings.Split(value, ",") {
			if id = strings.TrimSpace(id); id != "" {
				if _, exists := tagIDSet[id]; !exists {
					tagIDSet[id] = struct{}{}
					tagIDs = append(tagIDs, id)
				}
			}
		}
	}
	tagMatchMode := c.DefaultQuery("tagMatchMode", "any")
	dataList, total, err := processors.Performer{DB: access.DB(c)}.DataList(performerBasesId, fetchCount, page, limit, search, star, cup, charIndex, sortMode, countFilesBasesId, tagIDs, tagMatchMode)
	if err := ResError(c, err); err != nil {
		return
	}
	resDataList := datatype.ResDataList{
		DataList: dataList,
		Total:    total,
	}
	response.OkWithData(resDataList, c)
}

func (Performer) ListTopPreferredPerformers(c *gin.Context) {
	var par datatype.ReqParam_TopPreferredPerformers
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	// 常用演员接口也可能出现在某个具体文件库首页，需要按当前文件库统计角标数量。
	countFilesBasesId := c.Query("countFilesBasesId")
	dataList, err := processors.Performer{DB: access.DB(c)}.ListTopPreferredPerformers(par.PreferredIds, par.MainPerformerBasesId, par.ShieldNoPerformerPhoto, par.Limit, countFilesBasesId, models.SidebarPerformerOptions{SortMode: par.SortMode, RecentDays: par.RecentDays})
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}

func (Performer) RecycleBin(c *gin.Context) {
	performerBasesId := c.Param("performerBasesId")
	dataList, err := processors.Performer{DB: access.DB(c)}.RecycleBin(performerBasesId)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(dataList, c)
}

func (Performer) CreatePerformer(c *gin.Context) {
	var par datatype.ReqParam_PerformerData
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	info, err := processors.Performer{DB: access.DB(c)}.Create(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Performer) UpdatePerformer(c *gin.Context) {
	var par datatype.ReqParam_PerformerData
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	info, err := processors.Performer{DB: access.DB(c)}.Update(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}
func (Performer) UpdatePerformerStatus(c *gin.Context) {
	var par datatype.ReqParam_PerformerStatus
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Performer{DB: access.DB(c)}.UpdatePerformerStatus(par.ID, par.Status)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (Performer) BatchSetStars(c *gin.Context) {
	var par datatype.ReqParam_PerformerBatchStars
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	result, err := processors.Performer{DB: access.DB(c)}.BatchSetStars(par.PerformerIds, par.Stars)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(result, c)
}

func (Performer) BatchUpdateStatus(c *gin.Context) {
	var par datatype.ReqParam_PerformerBatchStatus
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	result, err := processors.Performer{DB: access.DB(c)}.BatchUpdateStatus(par.PerformerIds, par.Status)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(result, c)
}

func (Performer) BatchSetTags(c *gin.Context) {
	var par datatype.ReqParam_PerformerBatchTags
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	result, err := processors.Performer{DB: access.DB(c)}.BatchSetTags(par.PerformerIds, par.TagIds, par.PerformerBasesId, par.Mode)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(result, c)
}

func (Performer) BatchMigrate(c *gin.Context) {
	var par datatype.ReqParam_PerformerBatchMigrate
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	result, err := processors.Performer{DB: access.DB(c)}.BatchMigrate(par.PerformerIds, par.PerformerBasesId)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(result, c)
}

func (Performer) PerformerBasesUpdate(c *gin.Context) {
	var par datatype.ReqParam_UpdatePerformerBases
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.PerformerBases{DB: access.DB(c)}.Update(&par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (Performer) ExportPerformerBases(c *gin.Context) {
	id := c.Param("id")
	jsonData, err := processors.PerformerBases{DB: access.DB(c)}.Export(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(jsonData, c)
}
func (Performer) ImportPerformerBases(c *gin.Context) {
	var par datatype.ReqParam_ImportPerformerBases
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	importNum, err := processors.PerformerBases{DB: access.DB(c)}.Import(par.PerformerDatabaseId, par.Content, par.ReconstructId)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(importNum, c)
}

func (Performer) CreatePerformerBases(c *gin.Context) {
	var par datatype.ReqParam_CreatePerformerBases
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	id, err := processors.PerformerBases{DB: access.DB(c)}.Create(par.Name)
	if err := ResError(c, err); err != nil {
		return
	}
	info, err := processors.PerformerBases{DB: access.DB(c)}.InfoById(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(info, c)
}

// DeletePerformerBases 真实删除演员库。
// 演员库可能被演员数据和文件库关联关系引用，所以删除前的业务校验放在 processors 层集中处理。
func (Performer) DeletePerformerBases(c *gin.Context) {
	id := c.Param("id")
	err := processors.PerformerBases{DB: access.DB(c)}.DeleteByID(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Performer) DeletePerformer(c *gin.Context) {
	id := c.Param("id")
	err := processors.Performer{DB: access.DB(c)}.DeleteByID(id)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (Performer) MigratePerformer(c *gin.Context) {
	var par datatype.ReqParam_MigratePerformer
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.Performer{DB: access.DB(c)}.MigratePerformer(par.PerformerId, par.PerformerBasesId)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
