package controllers

import (
	"cm_collectors_server/access"
	"cm_collectors_server/processors"
	"cm_collectors_server/response"

	"github.com/gin-gonic/gin"
)

type SearchFavorite struct{}

func (SearchFavorite) List(c *gin.Context) {
	list, err := processors.SearchFavorite{DB: access.DB(c)}.List(c.Param("filesBasesId"))
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(list, c)
}

func (SearchFavorite) Create(c *gin.Context) {
	var input processors.SearchFavoriteInput
	if err := ParameterHandleShouldBindJSON(c, &input); err != nil {
		return
	}
	favorite, err := processors.SearchFavorite{DB: access.DB(c)}.Create(input)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(favorite, c)
}

func (SearchFavorite) Update(c *gin.Context) {
	var input processors.SearchFavoriteUpdateInput
	if err := ParameterHandleShouldBindJSON(c, &input); err != nil {
		return
	}
	favorite, err := processors.SearchFavorite{DB: access.DB(c)}.Update(c.Param("id"), input)
	if err := ResError(c, err); err != nil {
		return
	}
	response.OkWithData(favorite, c)
}

func (SearchFavorite) Delete(c *gin.Context) {
	if err := (processors.SearchFavorite{DB: access.DB(c)}).Delete(c.Param("id")); err != nil {
		ResError(c, err)
		return
	}
	response.OkWithData(true, c)
}
