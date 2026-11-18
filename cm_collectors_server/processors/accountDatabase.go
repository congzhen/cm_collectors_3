package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/models"
	"gorm.io/gorm"
)

func mayCollectMetadata(db *gorm.DB) bool {
	s := models.ScopeOf(db)
	return s == nil || !s.Restricted
}

func (p Resources) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p FilesBases) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p Performer) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p PerformerBases) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p Tag) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p TagClass) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p SearchFavorite) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p TvboxRecommend) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p TVBox) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
func (p App) database() *gorm.DB {
	if p.DB != nil {
		return p.DB
	}
	return core.DBS()
}
