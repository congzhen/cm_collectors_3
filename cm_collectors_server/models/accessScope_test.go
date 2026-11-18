package models

import (
	"cm_collectors_server/datatype"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"testing"
	"time"
)

func TestScopedBrowseQueriesAndPersonalUpdates(t *testing.T) {
	db := accountScopeDB(t)
	db.Model(&Resources{}).Where("1 = 1").Update("mode", datatype.E_resourceMode_Movies)
	db.Create(&ResourcesDramaSeries{ID: "public-episode", ResourcesID: "public"})
	db.Create(&ResourcesDramaSeries{ID: "private-episode", ResourcesID: "private"})
	scoped := WithAccessScope(db, &AccessScope{Restricted: true, Libraries: []string{"public"}, Personal: true, OwnerID: "reader"})
	for _, library := range []string{"public", "private"} {
		want := 1
		if library == "private" {
			want = 0
		}
		for _, sort := range []datatype.E_searchSort{"addTimeDesc", "lastPlayTimeDesc", "fileSizeDesc", "random"} {
			par := datatype.ReqParam_ResourcesList{FilesBasesId: library, ParPaging: datatype.ParPaging{Page: 1, Limit: 20, FetchCount: true}, SearchData: datatype.ReqParam_SearchData{Sort: sort}, RandomSeed: "test"}
			rows, total, err := (Resources{}).DataList(scoped, &par)
			if err != nil || int(total) != want || rows == nil || len(*rows) != want {
				t.Fatalf("%s/%s rows=%v total=%d err=%v", library, sort, rows, total, err)
			}
		}
		page, err := (CategoryBrowse{}).Summaries(scoped, CategoryBrowseRequest{FilesBasesID: library, Source: "performer", Limit: 20, Page: 1})
		if err != nil || int(page.ResourceTotal) != want {
			t.Fatalf("category %s: %#v %v", library, page, err)
		}
		stats, err := (Resources{}).FileSizeStats(scoped, &datatype.ReqParam_ResourceFileSizeStats{FilesBasesId: library}, 1)
		if err != nil || int(stats.TotalFiles) != want {
			t.Fatalf("stats %s: %#v %v", library, stats, err)
		}
	}
	db.Create(&SearchFavorite{ID: "admin-favorite", OwnerID: "admin", FilesBasesID: "public"})
	result := scoped.Model(&SearchFavorite{}).Where("id = ?", "admin-favorite").Update("sort", 999)
	if result.Error != nil || result.RowsAffected != 0 {
		t.Fatalf("other owner's favorite changed: %v", result.Error)
	}
}

func TestMomentScopeUsesProductionSingularTable(t *testing.T) {
	db := accountScopeDB(t)
	if err := db.AutoMigrate(&VideoMoment{}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"public", "private"} {
		if err := db.Create(&VideoMoment{ID: id, ResourceID: id}).Error; err != nil {
			t.Fatal(err)
		}
	}
	scoped := WithAccessScope(db, &AccessScope{Restricted: true, Libraries: []string{"public"}})
	var rows []VideoMoment
	if err := scoped.Find(&rows).Error; err != nil || len(rows) != 1 || rows[0].ID != "public" {
		t.Fatalf("moment scope failed: %#v %v", rows, err)
	}
	var count int64
	if err := scoped.Model(&VideoMoment{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("moment count %d: %v", count, err)
	}
}

func accountScopeDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{NamingStrategy: schema.NamingStrategy{SingularTable: true}})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	if err = db.AutoMigrate(&FilesBases{}, &Performer{}, &PerformerBases{}, &Tag{}, &TagClass{}, &FilesRelatedPerformerBases{}, &Resources{}, &ResourcesDramaSeries{}, &ResourcesPerformers{}, &ResourcesDirectors{}, &ResourcesTags{}, &ResourcesVideoMetadata{}, &PerformerTag{}, &PerformerTagClass{}, &PerformersTags{}, &TvboxRecommend{}); err != nil {
		t.Fatal(err)
	}
	if err = MigrateAccounts(db); err != nil {
		t.Fatal(err)
	}
	RegJoinTable(db)
	if err = RegisterAccessScope(db); err != nil {
		t.Fatal(err)
	}
	for _, lib := range []string{"public", "private"} {
		db.Create(&FilesBases{ID: lib, Name: lib})
		db.Create(&FilesRelatedPerformerBases{ID: lib, FilesBasesID: lib, PerformerBasesID: "shared"})
		db.Create(&Resources{ID: lib, FilesBasesID: lib, Title: lib, Status: true})
		db.Create(&ResourcesPerformers{ID: lib, ResourcesID: lib, PerformerID: "actor"})
	}
	db.Create(&Performer{ID: "actor", PerformerBasesID: "shared", Name: "actor", Status: true})
	return db
}
func TestAccessScopeFiltersBeforePaginationAndCounts(t *testing.T) {
	db := accountScopeDB(t)
	scoped := WithAccessScope(db, &AccessScope{Restricted: true, Libraries: []string{"public"}})
	var rows []Resources
	var count int64
	if err := scoped.Model(&Resources{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("count %d: %v", count, err)
	}
	if err := scoped.Order("id").Limit(1).Find(&rows).Error; err != nil || len(rows) != 1 || rows[0].ID != "public" {
		t.Fatalf("rows %#v: %v", rows, err)
	}
	counts, err := (Performer{}).resourceCountMap(scoped, []string{"actor"}, "")
	if err != nil || counts["actor"] != 1 {
		t.Fatalf("shared performer count %#v: %v", counts, err)
	}
	var ranked []performerResourceCount
	if err := (Performer{}).resourceCountSortQuery(scoped, "shared", "").Scan(&ranked).Error; err != nil || len(ranked) != 1 || ranked[0].ResourceCount != 1 {
		t.Fatalf("rank %#v: %v", ranked, err)
	}
	empty := WithAccessScope(db, &AccessScope{Restricted: true, Libraries: []string{}})
	if err := empty.Model(&Resources{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("empty scope count %d %v", count, err)
	}
	db.Model(&Resources{}).Count(&count)
	if count != 2 {
		t.Fatal("scope leaked into global DB")
	}
}
func TestPersonalRecordsSurviveModeChangesAndAreIsolated(t *testing.T) {
	db := accountScopeDB(t)
	db.Create(&SearchFavorite{ID: "a", OwnerID: "admin", FilesBasesID: "public"})
	db.Create(&SearchFavorite{ID: "b", OwnerID: "user", FilesBasesID: "public"})
	db.Create(&AccountPlayback{UserID: "admin", ResourceID: "public", LastPlayFile: "admin-file", UpdatedAt: time.Now()})
	admin := WithAccessScope(db, &AccessScope{Personal: true, OwnerID: "admin"})
	user := WithAccessScope(db, &AccessScope{Personal: true, OwnerID: "user", Restricted: true, Libraries: []string{"public"}})
	favorites, err := (SearchFavorite{}).List(user, "public")
	if err != nil || len(favorites) != 1 || favorites[0].ID != "b" {
		t.Fatalf("favorites %#v %v", favorites, err)
	}
	if err := (SearchFavorite{}).Delete(user, "a"); err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Model(&SearchFavorite{}).Where("id = ?", "a").Count(&n)
	if n != 1 {
		t.Fatal("cross user deletion")
	}
	var r Resources
	if err := user.First(&r, "id = ?", "public").Error; err != nil {
		t.Fatal(err)
	}
	if r.LastPlayTime != nil || r.LastPlayFile != "" {
		t.Fatal("history leaked")
	}
	if err := admin.First(&r, "id = ?", "public").Error; err != nil {
		t.Fatal(err)
	}
	if r.LastPlayFile != "admin-file" {
		t.Fatal("single user history not restored")
	}
}
