package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/errorMessage"
	"cm_collectors_server/internal/selfupdate"
	"cm_collectors_server/processors"
	"cm_collectors_server/response"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
)

type App struct{}

func (App) Data(c *gin.Context) {
	appData, err := processors.App{DB: access.DB(c)}.InitData()
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(appData, c)
}

func (App) GetConfig(c *gin.Context) {
	config := processors.App{DB: access.DB(c)}.GetConfig()
	response.OkWithData(config, c)
}

func (App) SetConfig(c *gin.Context) {
	var par datatype.App_SystemConfig
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.App{DB: access.DB(c)}.SetConfig(par)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (App) Shutdown(c *gin.Context) {
	if !(processors.App{DB: access.DB(c)}).ShutdownAllowed() {
		errData, _ := errorMessage.GetErrorData(errorMessage.Err_Current_Server_Has_Been_Set_To_Disallow_This_Peration)
		response.FailWithCodeMsg(
			errData.Code,
			errData.Msg,
			c,
		)
		return
	}
	response.OkWithData(true, c)
	go func() {
		time.Sleep(100 * time.Millisecond)
		core.InvokeShutdownHandler()
	}()
}

// Preserve the legacy string response while sharing bounded, cached update checks.
func (App) GetUpdateSoftConfig(c *gin.Context) {
	var result selfupdate.CheckResult
	var err error
	if selfupdate.Default != nil {
		result, err = selfupdate.Default.Check(c.Request.Context(), false)
	} else {
		result, err = selfupdate.Check(c.Request.Context(), core.GetUpdateSoftConfigURL())
	}
	if err != nil {
		response.FailWithMessage("请求更新配置失败: "+err.Error(), c)
		return
	}
	body, err := json.Marshal(result.Manifest)
	if err != nil {
		response.FailWithMessage("解析更新配置失败", c)
		return
	}
	response.OkWithData(string(body), c)
}

func (App) DatabaseCleanup(c *gin.Context) {
	var par datatype.ReqParam_DatabaseCleanup
	if err := ParameterHandleShouldBindJSON(c, &par); err != nil {
		return
	}
	err := processors.DatabaseTool{}.DatabaseCleanup(par.FilesBasesIds, par.ClearItems)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
func (App) DBBackupList(c *gin.Context) {
	files, err := processors.DatabaseTool{}.GetDBBackupList()
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(files, c)
}
func (App) DeleteDbBackup(c *gin.Context) {
	err := processors.DatabaseTool{}.DeleteDbBackup(c.Param("fileName"))
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (App) AutoBackupState(c *gin.Context) {
	data, err := processors.AutoBackup{}.StateData()
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(data, c)
}

func (App) AutoBackupList(c *gin.Context) {
	files, err := processors.AutoBackup{}.AutoBackupList()
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(files, c)
}

func (App) RunAutoBackup(c *gin.Context) {
	err := processors.AutoBackup{}.ManualRun()
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}

func (App) DeleteAutoBackup(c *gin.Context) {
	err := processors.AutoBackup{}.DeleteAutoBackup(c.Param("fileName"))
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(true, c)
}
