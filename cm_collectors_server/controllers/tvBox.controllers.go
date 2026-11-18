package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/core"
	"cm_collectors_server/processors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type TVBox struct{}

func (TVBox) CheckTvBoxEnabled() bool {
	return core.Config.General.TvBoxEnabled
}

// Home TVBox主页配置接口
func (t TVBox) Home(c *gin.Context) {

	if !t.CheckTvBoxEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "服务未开启",
			"message": "TVBox服务当前未启用，请在系统设置中开启TVBox功能",
		})
		return
	}

	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	home := map[string]interface{}{
		"spider": "",
		"sites": []map[string]interface{}{
			{
				"key":         "local_videos",
				"name":        core.Config.General.LogoName,
				"type":        1,
				"api":         tvScheme(c) + "://" + c.Request.Host + "/api/tvbox/sites/videos?tvKey=" + url.QueryEscape(tvAccessKey(c)),
				"searchable":  1,
				"quickSearch": 1,
				"filterable":  1,
			},
		},
		"lives":  []interface{}{},
		"parses": []interface{}{},
		"flags":  []string{},
		"ijk":    []interface{}{},
		"ads":    []string{},
	}

	c.JSON(http.StatusOK, home)
}

// Videos 提供视频分类和列表
func (t TVBox) Videos(c *gin.Context) {

	if !t.CheckTvBoxEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error":   "服务未开启",
			"message": "TVBox服务当前未启用，请在系统设置中开启TVBox功能",
		})
		return
	}

	id := c.Query("ids")
	if id != "" {
		ids := strings.Split(id, ",")
		videos, err := processors.TVBox{DB: access.DB(c), Key: tvAccessKey(c), Scheme: tvScheme(c)}.VideoDetail(c.Request.Host, ids)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
		c.JSON(http.StatusOK, videos)
		return
	}

	// 获取分类参数
	typeId := c.Query("t")
	if typeId == "" {
		typeId = c.Query("type")
	}

	// 获取分页参数
	pageStr := c.Query("pg")
	if pageStr == "" {
		pageStr = "1"
	}
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}

	limit := 60

	// 获取搜索关键词参数
	keyword := c.Query("wd")
	if keyword == "" {
		keyword = c.Query("search")
	}
	videos, err := processors.TVBox{DB: access.DB(c), Key: tvAccessKey(c), Scheme: tvScheme(c)}.Videos(c.Request.Host, typeId, keyword, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}
	c.JSON(http.StatusOK, videos)
}

func tvScheme(c *gin.Context) string {
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		return "https"
	}
	return "http"
}

func tvAccessKey(c *gin.Context) string {
	if access.Get(c).SubscriptionID == "default" {
		return "default"
	}
	return access.TVKey(c)
}
