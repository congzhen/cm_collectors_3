package models

import (
	"cm_collectors_server/datatype"
	"context"
	"database/sql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strconv"
	"strings"
)

type accessScopeKey struct{}
type AccessScope struct {
	Restricted bool
	Libraries  []string
	OwnerID    string
	Personal   bool
}

func ScopeOf(db *gorm.DB) *AccessScope {
	s, _ := db.Statement.Context.Value(accessScopeKey{}).(*AccessScope)
	return s
}
func WithAccessScope(db *gorm.DB, s *AccessScope) *gorm.DB {
	return db.WithContext(context.WithValue(db.Statement.Context, accessScopeKey{}, s))
}
func RegisterAccessScope(db *gorm.DB) error {
	if err := db.Callback().Query().After("gorm:after_query").Register("accounts:personal", fillPersonalPlayback); err != nil {
		return err
	}
	if err := db.Callback().Query().Before("gorm:query").Register("accounts:scope", applyAccessScope); err != nil {
		return err
	}
	if err := db.Callback().Row().Before("gorm:row").Register("accounts:row_scope", applyAccessScope); err != nil {
		return err
	}
	if err := db.Callback().Update().Before("gorm:update").Register("accounts:update_scope", applyAccessScope); err != nil {
		return err
	}
	return db.Callback().Delete().Before("gorm:delete").Register("accounts:delete_scope", applyAccessScope)
}
func fillPersonalPlayback(db *gorm.DB) {
	s := ScopeOf(db)
	if s == nil || !s.Personal || db.Error != nil {
		return
	}
	var rows []*Resources
	switch v := db.Statement.Dest.(type) {
	case *Resources:
		rows = append(rows, v)
	case *[]Resources:
		for n := range *v {
			rows = append(rows, &(*v)[n])
		}
	default:
		return
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	if len(ids) == 0 {
		return
	}
	var records []AccountPlayback
	if err := db.Session(&gorm.Session{NewDB: true}).Where("user_id = ? AND resource_id IN ?", s.OwnerID, ids).Find(&records).Error; err != nil {
		db.AddError(err)
		return
	}
	byID := map[string]AccountPlayback{}
	for _, r := range records {
		byID[r.ResourceID] = r
	}
	for _, r := range rows {
		r.LastPlayTime = nil
		r.LastPlayFile = ""
		if p, ok := byID[r.ID]; ok {
			t := datatype.CustomTime(p.UpdatedAt)
			r.LastPlayTime = &t
			r.LastPlayFile = p.LastPlayFile
		}
	}
}
func applyAccessScope(db *gorm.DB) {
	s := ScopeOf(db)
	if s == nil || db.Statement.SQL.Len() > 0 {
		return
	}
	table := db.Statement.Table
	source := table
	if db.Statement.TableExpr != nil {
		parts := strings.Fields(strings.ReplaceAll(db.Statement.TableExpr.SQL, "`", ""))
		if len(parts) > 0 {
			source = parts[0]
		}
	}
	add := func(q string, args ...any) {
		db.Statement.AddClause(clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: q, Vars: args}}})
	}
	col := func(name string) string { return "`" + table + "`.`" + name + "`" }
	if source == "search_favorites" && s.Personal {
		add(col("owner_id")+" = ?", s.OwnerID)
	}
	if !s.Restricted {
		return
	}
	switch source {
	case "search_favorites":
		add(col("files_bases_id")+" IN ?", s.Libraries)
	case "resource_group_names", "resources", "filesRelatedPerformerBases", "tagClass", "filesBasesSetting":
		add(col("filesBases_id")+" IN ?", s.Libraries)
	case "filesBases":
		add(col("id")+" IN ?", s.Libraries)
	case "performerBases":
		add(col("id")+" IN (SELECT performerBases_id FROM filesRelatedPerformerBases WHERE filesBases_id IN ?)", s.Libraries)
	case "performer", "performerTagClass":
		add(col("performerBases_id")+" IN (SELECT performerBases_id FROM filesRelatedPerformerBases WHERE filesBases_id IN ?)", s.Libraries)
	case "performerTag":
		add(col("performerTagClass_id")+" IN (SELECT id FROM performerTagClass WHERE performerBases_id IN (SELECT performerBases_id FROM filesRelatedPerformerBases WHERE filesBases_id IN ?))", s.Libraries)
	case "tag":
		add(col("tagClass_id")+" IN (SELECT id FROM tagClass WHERE filesBases_id IN ?)", s.Libraries)
	case "resourcesDramaSeries", "resourcesPerformers", "resourcesDirectors", "resourcesTags":
		add(col("resources_id")+" IN (SELECT id FROM resources WHERE filesBases_id IN ?)", s.Libraries)
	case "video_moment", "video_moments":
		add(col("resource_id")+" IN (SELECT id FROM resources WHERE filesBases_id IN ?)", s.Libraries)
	case "tvbox_recommend":
		add(col("resourceId")+" IN (SELECT id FROM resources WHERE filesBases_id IN ?)", s.Libraries)
	}
}

// Legacy aggregate SQL uses literal resource joins; scope those explicitly too.
func AccessRaw(db *gorm.DB, query string, args ...any) *gorm.DB {
	if s := ScopeOf(db); s != nil && s.Restricted && strings.Contains(query, "resources.status = 1") {
		query = strings.ReplaceAll(query, "resources.status = 1", "resources.status = 1 AND resources.filesBases_id IN @accessLibraries")
		// Named arguments cannot be mixed reliably with positional arguments in all
		// dialects. Replace each positional placeholder with its own named parameter.
		for n, arg := range args {
			name := fmtAccessArg(n)
			query = strings.Replace(query, "?", "@"+name, 1)
			args[n] = sql.Named(name, arg)
		}
		args = append(args, sql.Named("accessLibraries", s.Libraries))
	}
	return db.Raw(query, args...)
}
func fmtAccessArg(n int) string { return "scopeArg" + strconv.Itoa(n) }
