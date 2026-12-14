package models

import (
	"bytes"
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"crypto/sha256"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type Resources struct {
	AssociationGroupID    string                  `json:"associationGroupId" gorm:"column:association_group_id;type:char(20);index:idx_resource_association_group;default:''"`
	AssociationGroupSort  int                     `json:"associationGroupSort" gorm:"column:association_group_sort;default:0"`
	ID                    string                  `json:"id" gorm:"primaryKey;type:char(20);"`
	FilesBasesID          string                  `json:"filesBases_id" gorm:"column:filesBases_id;type:char(20);index:idx_resources_filesBasesID"`
	Title                 string                  `json:"title" gorm:"type:varchar(200);"`
	Subtitle              string                  `json:"subtitle" gorm:"type:varchar(300);"`
	KeyWords              string                  `json:"keyWords" gorm:"column:keyWords;type:varchar(500);"`
	IssueNumber           string                  `json:"issueNumber" gorm:"column:issueNumber;type:varchar(200);"`
	Mode                  datatype.E_resourceMode `json:"mode" gorm:"type:varchar(20);"`
	CoverPoster           string                  `json:"coverPoster" gorm:"column:coverPoster;type:varchar(100);"`
	CoverPosterMode       int                     `json:"coverPosterMode" gorm:"column:coverPosterMode;type:int;default:0"`
	CoverPosterWidth      int                     `json:"coverPosterWidth" gorm:"column:coverPosterWidth;type:int;"`
	CoverPosterHeight     int                     `json:"coverPosterHeight" gorm:"column:coverPosterHeight;type:int;"`
	IssuingDate           *datatype.CustomDate    `json:"issuingDate" gorm:"column:issuingDate;type:date;"`
	Country               string                  `json:"country" gorm:"type:varchar(50);"`
	Definition            string                  `json:"definition" gorm:"type:varchar(50);"`
	Stars                 int                     `json:"stars" gorm:"type:int;"`
	Score                 float64                 `json:"score" gorm:"type:float64;"`
	Hot                   int                     `json:"hot" gorm:"type:int;"`
	LastPlayTime          *datatype.CustomTime    `json:"lastPlayTime" gorm:"column:lastPlayTime;type:datetime;"`
	LastPlayFile          string                  `json:"lastPlayFile" gorm:"column:lastPlayFile;type:varchar(500);"`
	Abstract              string                  `json:"abstract" gorm:"type:text;"`
	PinToTop              int64                   `json:"pinToTop" gorm:"type:int;default:0"`
	LastScraperUpdateTime *datatype.CustomDate    `json:"lastScraperUpdateTime" gorm:"column:lastScraperUpdateTime;type:date;default:NULL"`
	CreatedAt             *datatype.CustomTime    `json:"addTime" gorm:"column:addTime;type:datetime"`
	Status                bool                    `json:"status" gorm:"type:tinyint(1);default:1"`
	Tags                  []Tag                   `json:"tags" gorm:"many2many:resourcesTags;joinForeignKey:ResourcesID;joinReferences:TagID"`
	Performers            []Performer             `json:"performers" gorm:"many2many:resourcesPerformers;joinForeignKey:ResourcesID;joinReferences:PerformerID"`
	Directors             []Performer             `json:"directors" gorm:"many2many:resourcesDirectors;joinForeignKey:ResourcesID;joinReferences:PerformerID"`
	ResourcesDramaSeries  []ResourcesDramaSeries  `json:"dramaSeries" gorm:"foreignKey:ResourcesID;references:ID"`
}

func (Resources) TableName() string {
	return "resources"
}

func (Resources) Preload(db *gorm.DB) *gorm.DB {
	return db.Preload("Performers").Preload("Directors").
		Preload("Tags", func(db *gorm.DB) *gorm.DB {
			return db.Joins("LEFT JOIN tagClass ON tag.tagClass_id = tagClass.id").
				Order("tagClass.sort asc, tag.sort asc")
		}).
		Preload("ResourcesDramaSeries", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort asc, src asc, id asc")
		}).
		Preload("ResourcesDramaSeries.VideoMetadata")
}

func (t Resources) Info(db *gorm.DB, id string) (*Resources, error) {
	var info Resources
	err := t.Preload(db).First(&info, "id = ?", id).Error
	if err != nil {
		return &info, err
	}
	if info.Tags == nil {
		info.Tags = []Tag{}
	}
	if info.Performers == nil {
		info.Performers = []Performer{}
	}
	if info.Directors == nil {
		info.Directors = []Performer{}
	}
	// 资源详情中的演员来自 Preload，缺少当前资源文件库下的 ResourceCount。
	// 包装成单元素切片后复用批量回填逻辑，保证详情页和列表页的角标口径一致。
	dataList := []Resources{info}
	err = Performer{}.fillResourceCountsForResources(db, dataList)
	info = dataList[0]
	return &info, err
}
func (t Resources) DataCountByPerformerId(db *gorm.DB, filesBasesId, performerId string) (int64, error) {
	var total int64
	err := db.Model(Resources{}).
		Where("filesBases_id = ? and status = 1", filesBasesId).
		Where(`
			EXISTS (SELECT 1 FROM resourcesPerformers WHERE resources_id = resources.id AND performer_id = ?)
			OR EXISTS (SELECT 1 FROM resourcesDirectors WHERE resources_id = resources.id AND performer_id = ?)
		`, performerId, performerId).
		Count(&total).Error
	return total, err
}

// CountByFilesBasesID 统计指定文件库下的资源数量。
// 真实删除文件库前必须先调用它确认资源数量为 0，避免把仍有资源的数据入口删掉。
func (Resources) CountByFilesBasesID(db *gorm.DB, filesBasesID string) (int64, error) {
	var total int64
	err := db.Model(&Resources{}).Where("filesBases_id = ?", filesBasesID).Count(&total).Error
	return total, err
}
func (t Resources) DataListAllSearch(db *gorm.DB, searchText string, page, limit int) (*[]Resources, int64, error) {
	var dataList []Resources
	var total int64
	offset := (page - 1) * limit

	countQ := db.Model(&Resources{})
	listQ := t.Preload(db).Model(&Resources{})
	if searchText != "" {
		like := "%" + searchText + "%"
		countQ = countQ.Where("(title LIKE ? OR issueNumber LIKE ?)", like, like)
		listQ = listQ.Where("(title LIKE ? OR issueNumber LIKE ?)", like, like)
	}
	if err := countQ.Count(&total).Error; err != nil {
		return &dataList, 0, err
	}
	if err := listQ.Order("addTime desc").Limit(limit).Offset(offset).Find(&dataList).Error; err != nil {
		return &dataList, total, err
	}
	err := Performer{}.fillResourceCountsForResources(db, dataList)
	return &dataList, total, err
}

func (t Resources) DataListAll(db *gorm.DB, page, limit int) (*[]Resources, error) {
	offset := (page - 1) * limit
	var dataList []Resources
	err := t.Preload(db).Model(&Resources{}).Order("addTime desc").Limit(limit).Offset(offset).Find(&dataList).Error
	if err != nil {
		return &dataList, err
	}
	err = Performer{}.fillResourceCountsForResources(db, dataList)
	return &dataList, err
}
func (t Resources) DataListByIds(db *gorm.DB, ids []string) (*[]Resources, error) {
	var dataList []Resources
	err := t.Preload(db).Model(&Resources{}).Where("id in (?)", ids).Order("addTime desc").Find(&dataList).Error
	if err != nil {
		return &dataList, err
	}
	err = Performer{}.fillResourceCountsForResources(db, dataList)
	return &dataList, err
}

// 获取随机的指定数量的记录
func (t Resources) DataListCasualView(db *gorm.DB, filesBasesId string, quantity int) (*[]Resources, error) {
	var dataList []Resources
	if quantity <= 0 {
		return &dataList, nil
	}
	// 获取满足条件的记录总数
	var total int64
	err := db.Model(&Resources{}).Where("filesBases_id = ?", filesBasesId).Count(&total).Error
	if err != nil {
		return nil, err
	}
	if total == 0 {
		return &dataList, nil // 没有数据时返回空列表
	}
	db = t.Preload(db).Model(&Resources{}).Where("filesBases_id = ?", filesBasesId)
	// 根据数据库类型使用相应的随机函数进行排序
	db = t.db_random(db)
	err = db.Limit(quantity).Find(&dataList).Error
	if err != nil {
		return &dataList, err
	}
	err = Performer{}.fillResourceCountsForResources(db, dataList)

	return &dataList, err
}

func (t Resources) DataListHistory(db *gorm.DB, filesBasesId string, quantity int) (*[]Resources, error) {
	if s := ScopeOf(db); s != nil && s.Personal {
		var list []Resources
		if quantity < 1 || quantity > 500 {
			quantity = 50
		}
		err := t.Preload(db).Model(&Resources{}).Joins("JOIN account_playback ap ON ap.resource_id = resources.id AND ap.user_id = ?", s.OwnerID).Where("resources.filesBases_id = ?", filesBasesId).Order("ap.updated_at DESC").Limit(quantity).Find(&list).Error
		return &list, err
	}
	var dataList []Resources
	err := t.Preload(db).Model(&Resources{}).Where("filesBases_id = ?", filesBasesId).Order("lastPlayTime desc").Limit(quantity).Find(&dataList).Error
	if err != nil {
		return &dataList, err
	}
	err = Performer{}.fillResourceCountsForResources(db, dataList)
	return &dataList, err
}
func (t Resources) DataListHot(db *gorm.DB, filesBasesId string, quantity int) (*[]Resources, error) {
	var dataList []Resources
	err := t.Preload(db).Model(&Resources{}).Where("filesBases_id = ?", filesBasesId).Order("hot desc").Limit(quantity).Find(&dataList).Error
	if err != nil {
		return &dataList, err
	}
	err = Performer{}.fillResourceCountsForResources(db, dataList)
	return &dataList, err
}

func (t Resources) DataList(db *gorm.DB, par *datatype.ReqParam_ResourcesList) (*[]Resources, int64, error) {
	var dataList []Resources
	var total int64
	offset := (par.Page - 1) * par.Limit
	query := db.Model(Resources{}).Where("filesBases_id = ?", par.FilesBasesId)
	query = t.setDbSearchData(query, &par.SearchData)
	if par.FetchCount {
		err := query.Count(&total).Error
		if err != nil {
			return nil, 0, err
		}
	}

	var err error
	if par.SearchData.Sort == datatype.E_searchSort_random && par.RandomSeed != "" {
		var ids []string
		idQuery := db.Model(Resources{}).Where("filesBases_id = ?", par.FilesBasesId)
		idQuery = t.setDbSearchData(idQuery, &par.SearchData)
		if err = idQuery.Pluck("id", &ids).Error; err != nil {
			return nil, 0, err
		}
		pageIDs := stableRandomResourcePage(ids, par.RandomSeed, offset, par.Limit)
		if len(pageIDs) > 0 {
			query = t.Preload(db).Model(Resources{}).Where("id IN ?", pageIDs)
			err = query.Find(&dataList).Error
			order := make(map[string]int, len(pageIDs))
			for index, id := range pageIDs {
				order[id] = index
			}
			sort.Slice(dataList, func(i, j int) bool {
				return order[dataList[i].ID] < order[dataList[j].ID]
			})
		}
	} else {
		query = t.Preload(db).Model(Resources{}).Where("filesBases_id = ?", par.FilesBasesId)
		query = t.setDbSearchData(query, &par.SearchData)
		query = t.setDbSearchDataOrder(query, par.SearchData.Sort, par.FilesBasesId).Limit(par.Limit).Offset(offset)
		err = query.Find(&dataList).Error
	}
	if err != nil {
		return nil, 0, err
	}
	// Preload 只负责拿演员/导演基础信息；资源数量按当前页资源批量回填，
	// 避免在演员 Preload SQL 中为每个演员嵌套 COUNT 子查询。
	err = Performer{}.fillResourceCountsForResources(db, dataList)
	if err != nil {
		return nil, 0, err
	}
	for i := range dataList {
		if dataList[i].Tags == nil {
			dataList[i].Tags = []Tag{}
		}
		if dataList[i].Performers == nil {
			dataList[i].Performers = []Performer{}
		}
		if dataList[i].Directors == nil {
			dataList[i].Directors = []Performer{}
		}
	}
	return &dataList, total, err
}

type stableRandomResource struct {
	id   string
	hash [sha256.Size]byte
}

// stableRandomResourcePage keeps random pagination stable for the lifetime of a seed.
func stableRandomResourcePage(ids []string, seed string, offset, limit int) []string {
	if offset < 0 || limit <= 0 || offset >= len(ids) {
		return []string{}
	}
	seedHash := sha256.Sum256([]byte(seed))
	items := make([]stableRandomResource, len(ids))
	buffer := make([]byte, sha256.Size, sha256.Size+64)
	copy(buffer, seedHash[:])
	for index, id := range ids {
		items[index] = stableRandomResource{
			id:   id,
			hash: sha256.Sum256(append(buffer[:sha256.Size], id...)),
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if comparison := bytes.Compare(items[i].hash[:], items[j].hash[:]); comparison != 0 {
			return comparison < 0
		}
		return items[i].id < items[j].id
	})
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	result := make([]string, end-offset)
	for index := offset; index < end; index++ {
		result[index-offset] = items[index].id
	}
	return result
}

// FileSizeStats 聚合当前筛选结果的全部视频分集，不受分页参数影响。
// 只统计当前元数据版本且探测成功的文件大小，避免把路径已变化后的旧大小计入总量。
func (t Resources) FileSizeStats(db *gorm.DB, par *datatype.ReqParam_ResourceFileSizeStats, metadataVersion int) (*datatype.ResourceFileSizeStats, error) {
	stats := &datatype.ResourceFileSizeStats{}
	resourceIDs := db.Model(&Resources{}).
		Select("resources.id").
		Where("filesBases_id = ?", par.FilesBasesId)
	resourceIDs = t.setDbSearchData(resourceIDs, &par.SearchData)

	err := db.Table("resourcesDramaSeries AS ds").
		Select(`
			COUNT(ds.id) AS total_files,
			COALESCE(SUM(CASE
				WHEN vm.file_size > 0 AND ((vm.probe_status = ? AND vm.metadata_version >= ?)
					OR vm.probe_status IN (?, ?))
				THEN 1 ELSE 0 END), 0) AS counted_files,
			COALESCE(SUM(CASE
				WHEN vm.file_size > 0 AND ((vm.probe_status = ? AND vm.metadata_version >= ?)
					OR vm.probe_status IN (?, ?))
				THEN vm.file_size ELSE 0 END), 0) AS total_size`,
			VideoMetadataStatusSuccess, metadataVersion,
			VideoMetadataStatusFailed, VideoMetadataStatusManual,
			VideoMetadataStatusSuccess, metadataVersion,
			VideoMetadataStatusFailed, VideoMetadataStatusManual).
		Joins("JOIN resources AS r ON r.id = ds.resources_id").
		Joins("LEFT JOIN resources_video_metadata AS vm ON vm.drama_series_id = ds.id").
		Where("r.mode IN ?", []datatype.E_resourceMode{
			datatype.E_resourceMode_Movies,
			datatype.E_resourceMode_VideoLink,
		}).
		Where("COALESCE(ds.video_metadata_excluded, 0) = 0").
		Where("r.id IN (?)", resourceIDs).
		Scan(stats).Error
	if err != nil {
		return stats, err
	}
	stats.UncountedFiles = stats.TotalFiles - stats.CountedFiles
	if stats.UncountedFiles < 0 {
		stats.UncountedFiles = 0
	}
	return stats, nil
}

func (t Resources) setDbSearchData(db *gorm.DB, searchData *datatype.ReqParam_SearchData) *gorm.DB {
	if len(searchData.SearchTextSlc) > 0 {
		// 使用参数化查询避免SQL注入风险
		var orConditions []string
		var params []interface{}

		for _, text := range searchData.SearchTextSlc {
			searchLike := "%" + text + "%"
			orConditions = append(orConditions, "(title LIKE ? OR issueNumber LIKE ?)")
			params = append(params, searchLike, searchLike)
		}

		// 将所有OR条件组合成一个整体条件，但仍使用参数化查询
		if len(orConditions) > 0 {
			condition := strings.Join(orConditions, " OR ")
			db = db.Where(condition, params...)
		}
	}
	db = t.setDbSearchGroup(db, "country", &searchData.Country)
	db = t.setDbSearchDefinition(db, &searchData.Definition)
	db = t.setDbSearchVideoCodec(db, &searchData.VideoCodec)
	db = t.setDbSearchGroup(db, "stars", &searchData.Star)
	db = t.setDbSearchYear(db, &searchData.Year)
	db = t.setDbSearchPerformer(db, &searchData.Performer)
	db = t.setDbSearchCup(db, &searchData.Cup)
	db = t.setDbSearchTags(db, &searchData.Tag)
	return db
}

func (Resources) setDbSearchDefinition(db *gorm.DB, group *datatype.I_searchGroup) *gorm.DB {
	if len(group.Options) == 0 {
		return db
	}
	conditions := make([]string, 0, len(group.Options))
	args := make([]interface{}, 0, len(group.Options)*3)
	for _, option := range group.Options {
		var minValue, maxValue int
		switch option {
		case "8K":
			minValue = 4320
		case "4K":
			minValue, maxValue = 2160, 4320
		case "2K":
			minValue, maxValue = 1440, 2160
		case "1080P":
			minValue, maxValue = 1080, 1440
		case "720P":
			minValue, maxValue = 720, 1080
		case "HighDefinition":
			minValue, maxValue = 480, 720
		case "StandardDefinition":
			minValue, maxValue = 1, 480
		default:
			continue
		}
		condition := `(resources.definition = ? OR EXISTS (
			SELECT 1 FROM resourcesDramaSeries ds
			JOIN resources_video_metadata vm ON vm.drama_series_id = ds.id
			WHERE ds.resources_id = resources.id
			  AND (CASE WHEN vm.width < vm.height THEN vm.width ELSE vm.height END) >= ?`
		args = append(args, option, minValue)
		if maxValue > 0 {
			condition += ` AND (CASE WHEN vm.width < vm.height THEN vm.width ELSE vm.height END) < ?`
			args = append(args, maxValue)
		}
		condition += `))`
		conditions = append(conditions, condition)
	}
	if len(conditions) == 0 {
		return db
	}
	query := "(" + strings.Join(conditions, " OR ") + ")"
	if group.Logic == datatype.E_searchLogic_not {
		query = "NOT " + query
	}
	return db.Where(query, args...)
}

func (Resources) setDbSearchVideoCodec(db *gorm.DB, group *datatype.I_searchGroup) *gorm.DB {
	if len(group.Options) == 0 {
		return db
	}
	query := `EXISTS (
		SELECT 1 FROM resourcesDramaSeries ds
		JOIN resources_video_metadata vm ON vm.drama_series_id = ds.id
		WHERE ds.resources_id = resources.id AND vm.video_codec IN ?
	)`
	if group.Logic == datatype.E_searchLogic_not {
		query = "NOT " + query
	}
	return db.Where(query, group.Options)
}
func (Resources) setDbSearchGroup(db *gorm.DB, field string, searchGroup *datatype.I_searchGroup) *gorm.DB {
	if len(searchGroup.Options) == 0 {
		return db
	}
	switch searchGroup.Logic {
	case datatype.E_searchLogic_single:
		// 单个等于查询
		db = db.Where(field+" = ?", searchGroup.Options[0])
	case datatype.E_searchLogic_multiOr:
		// 多个 OR 查询
		subQuery := core.DBS().Where(field+" = ?", searchGroup.Options[0])
		for _, option := range searchGroup.Options[1:] {
			subQuery.Or(field+" = ?", option)
		}
		db = db.Where(subQuery)

	case datatype.E_searchLogic_multiAnd:
		// 多个 AND 查询（例如 tag=1 AND tag=2）
		for _, option := range searchGroup.Options {
			db = db.Where(field+" = ?", option)
		}

	case datatype.E_searchLogic_not:
		// NOT IN 查询
		db = db.Where(field+" NOT IN (?)", searchGroup.Options)
	}

	return db
}

func (Resources) setDbSearchYear(db *gorm.DB, searchYearGroup *datatype.I_searchGroup) *gorm.DB {
	if len(searchYearGroup.Options) == 0 {
		return db
	}

	var conditions []string
	var params []interface{}

	for _, option := range searchYearGroup.Options {
		if option == datatype.V_Search_Before2000 {
			conditions = append(conditions, "issuingDate < ?")
			params = append(params, "2000-01-01")
		} else if year, err := strconv.Atoi(option); err == nil {
			startDate := fmt.Sprintf("%d-01-01", year)
			endDate := fmt.Sprintf("%d-12-31", year)
			conditions = append(conditions, "issuingDate BETWEEN ? AND ?")
			params = append(params, startDate, endDate)
		}
	}

	if len(conditions) > 0 {
		// 构建 OR 连接的条件
		query := "(" + strings.Join(conditions, " OR ") + ")"
		db = db.Where(query, params...)
	}

	return db
}

func (Resources) setDbSearchPerformer(db *gorm.DB, searchPerformerGroup *datatype.I_searchGroup) *gorm.DB {
	if len(searchPerformerGroup.Options) == 0 {
		return db
	}
	switch searchPerformerGroup.Logic {
	case datatype.E_searchLogic_single:
		// 单个等于查询
		if searchPerformerGroup.Options[0] == datatype.V_Search_Not {
			db = db.Where("(select count(*) from resourcesPerformers where resources_id = resources.id) = 0")
		} else {
			db = db.Where("id IN (SELECT resources_id FROM resourcesPerformers WHERE performer_id = ? UNION SELECT resources_id FROM resourcesDirectors WHERE performer_id = ?)", searchPerformerGroup.Options[0], searchPerformerGroup.Options[0])
		}
	case datatype.E_searchLogic_multiOr:
		// 多个 OR 查询
		// 构建 IN 查询，实现 OR 逻辑
		db = db.Where("id IN (SELECT resources_id FROM resourcesPerformers WHERE performer_id IN (?)) OR id IN (SELECT resources_id FROM resourcesDirectors WHERE performer_id IN (?))", searchPerformerGroup.Options, searchPerformerGroup.Options)

	case datatype.E_searchLogic_multiAnd:
		// 多个 AND 查询（例如 tag=1 AND tag=2）
		// 构建多个 EXISTS 子句，每个对应一个 performer_id
		for _, option := range searchPerformerGroup.Options {
			db = db.Where("EXISTS (SELECT 1 FROM resourcesPerformers WHERE performer_id = ? AND resources_id = resources.id) OR EXISTS (SELECT 1 FROM resourcesDirectors WHERE performer_id = ? AND resources_id = resources.id)", option, option)
		}
	case datatype.E_searchLogic_not:
		// NOT IN 查询
		// NOT IN 查询，排除具有特定 performer_id 的资源
		db = db.Where("NOT EXISTS (SELECT 1 FROM resourcesPerformers WHERE performer_id IN (?) AND resources_id = resources.id) AND NOT EXISTS (SELECT 1 FROM resourcesDirectors WHERE performer_id IN (?) AND resources_id = resources.id)", searchPerformerGroup.Options, searchPerformerGroup.Options)
	}
	return db
}

func (Resources) setDbSearchCup(db *gorm.DB, searchCupGroup *datatype.I_searchGroup) *gorm.DB {
	if len(searchCupGroup.Options) == 0 {
		return db
	}
	switch searchCupGroup.Logic {
	case datatype.E_searchLogic_single:
		db = db.Where("id in (select resources_id from resourcesPerformers where performer_id in (select id from performer where cup = ?))", searchCupGroup.Options[0])
	case datatype.E_searchLogic_multiOr:
		db = db.Where("id in (select resources_id from resourcesPerformers where performer_id in (select id from performer where cup in (?)))", searchCupGroup.Options)
	case datatype.E_searchLogic_multiAnd:
		for _, option := range searchCupGroup.Options {
			db = db.Where("EXISTS (SELECT 1 FROM resourcesPerformers WHERE performer_id in (select id from performer where cup = ?) AND resources_id = resources.id)", option)
		}
	case datatype.E_searchLogic_not:
		db = db.Where("NOT EXISTS (SELECT 1 FROM resourcesPerformers WHERE performer_id in (select id from performer where cup in (?)) AND resources_id = resources.id)", searchCupGroup.Options)
	}
	return db
}

func (Resources) setDbSearchTags(db *gorm.DB, tagGroupMap *map[string]datatype.I_searchGroup) *gorm.DB {
	for _, tagGroup := range *tagGroupMap {
		if len(tagGroup.Options) == 0 {
			continue
		}
		switch tagGroup.Logic {
		case datatype.E_searchLogic_single:
			db = db.Where("id in (select resources_id from resourcesTags where tag_id = ?)", tagGroup.Options[0])
		case datatype.E_searchLogic_multiOr:
			db = db.Where("id in (select resources_id from resourcesTags where tag_id in (?))", tagGroup.Options)
		case datatype.E_searchLogic_multiAnd:
			for _, option := range tagGroup.Options {
				db = db.Where("EXISTS (SELECT 1 FROM resourcesTags WHERE tag_id = ? AND resources_id = resources.id)", option)
			}
		case datatype.E_searchLogic_not:
			db = db.Where("NOT EXISTS (SELECT 1 FROM resourcesTags WHERE tag_id in (?) AND resources_id = resources.id)", tagGroup.Options)
		}
	}
	return db
}
func (Resources) getOrderClause(column string, descending bool) string {
	var collation string
	if core.DBS().Dialector.Name() == "mysql" {
		collation = " COLLATE utf8mb4_general_ci"
	} else if core.DBS().Dialector.Name() == "sqlite" {
		collation = " COLLATE NOCASE"
	} else {
		collation = ""
	}

	order := " ASC"
	if descending {
		order = " DESC"
	}

	return column + collation + order
}

func (t Resources) setDbSearchDataOrder(db *gorm.DB, searchSort datatype.E_searchSort, filesBasesID string) *gorm.DB {
	switch searchSort {
	case datatype.E_searchSort_addTimeAsc:
		db = db.Order("pin_to_top DESC, addTime ASC")
	case datatype.E_searchSort_addTimeDesc:
		db = db.Order("pin_to_top DESC, addTime DESC")
	case datatype.E_searchSort_issueNumberAsc:
		db = db.Order("pin_to_top DESC, " + t.getOrderClause("issueNumber", false) + ", addTime DESC")
	case datatype.E_searchSort_issueNumberDesc:
		db = db.Order("pin_to_top DESC, " + t.getOrderClause("issueNumber", true) + ", addTime DESC")
	case datatype.E_searchSort_scoreAsc:
		db = db.Order("pin_to_top DESC, score ASC, addTime DESC")
	case datatype.E_searchSort_scoreDesc:
		db = db.Order("pin_to_top DESC, score DESC, addTime DESC")
	case datatype.E_searchSort_starAsc:
		db = db.Order("pin_to_top DESC, stars ASC, addTime DESC")
	case datatype.E_searchSort_starDesc:
		db = db.Order("pin_to_top DESC, stars DESC, addTime DESC")
	case datatype.E_searchSort_issuingDateAsc:
		db = db.Order("pin_to_top DESC, issuingDate ASC, addTime DESC")
	case datatype.E_searchSort_issuingDateDesc:
		db = db.Order("pin_to_top DESC, issuingDate DESC, addTime DESC")
	case datatype.E_searchSort_titleAsc:
		db = db.Order("pin_to_top DESC, " + t.getOrderClause("keyWords", false) + ", addTime DESC")
	case datatype.E_searchSort_titleDesc:
		db = db.Order("pin_to_top DESC, " + t.getOrderClause("keyWords", true) + ", addTime DESC")
	case datatype.E_searchSort_resourceSizeAsc:
		db = t.setDbResourceVideoMetricOrder(db, filesBasesID, resourceVideoMetricSize, false)
	case datatype.E_searchSort_resourceSizeDesc:
		db = t.setDbResourceVideoMetricOrder(db, filesBasesID, resourceVideoMetricSize, true)
	case datatype.E_searchSort_durationAsc:
		db = t.setDbResourceVideoMetricOrder(db, filesBasesID, resourceVideoMetricDuration, false)
	case datatype.E_searchSort_durationDesc:
		db = t.setDbResourceVideoMetricOrder(db, filesBasesID, resourceVideoMetricDuration, true)
	case datatype.E_searchSort_bitRateAsc:
		db = t.setDbResourceVideoMetricOrder(db, filesBasesID, resourceVideoMetricBitRate, false)
	case datatype.E_searchSort_bitRateDesc:
		db = t.setDbResourceVideoMetricOrder(db, filesBasesID, resourceVideoMetricBitRate, true)
	case datatype.E_searchSort_history:
		if s := ScopeOf(db); s != nil && s.Personal {
			db = db.Joins("LEFT JOIN account_playback account_history ON account_history.resource_id = resources.id AND account_history.user_id = ?", s.OwnerID).Order("pin_to_top DESC, account_history.updated_at DESC, addTime DESC")
		} else {
			db = db.Order("pin_to_top DESC, lastPlayTime DESC, addTime DESC")
		}
	case datatype.E_searchSort_hot:
		db = db.Order("pin_to_top DESC, hot DESC, addTime DESC")
	case datatype.E_searchSort_random:
		db = t.db_random(db)
	default:
		db = db.Order("pin_to_top DESC, addTime DESC")
	}
	return db
}

type resourceVideoMetric string

const (
	resourceVideoMetricSize     resourceVideoMetric = "size"
	resourceVideoMetricDuration resourceVideoMetric = "duration"
	resourceVideoMetricBitRate  resourceVideoMetric = "bitRate"
)

// setDbResourceVideoMetricOrder 聚合资源下全部未排除视频分集后排序。
// 体积和时长使用总和，码率使用各分集已有视频码率的算术平均值；任一分集缺少当前有效值时，资源统一置后。
func (Resources) setDbResourceVideoMetricOrder(db *gorm.DB, filesBasesID string, metric resourceVideoMetric, descending bool) *gorm.DB {
	var validCondition string
	var metricExpression string
	var conditionVars []interface{}
	switch metric {
	case resourceVideoMetricDuration:
		validCondition = `metric_ds.durationSeconds > 0 AND ((metric_vm.probe_status = ? AND metric_vm.metadata_version >= ?) OR metric_vm.probe_status = ?)`
		metricExpression = `COALESCE(SUM(CASE WHEN ` + validCondition + ` THEN metric_ds.durationSeconds ELSE 0 END), 0)`
		conditionVars = []interface{}{VideoMetadataStatusSuccess, CurrentVideoMetadataVersion, VideoMetadataStatusManual}
	case resourceVideoMetricBitRate:
		validCondition = `metric_vm.video_bit_rate > 0 AND metric_vm.probe_status = ? AND metric_vm.metadata_version >= ?`
		metricExpression = `COALESCE(AVG(CASE WHEN ` + validCondition + ` THEN metric_vm.video_bit_rate ELSE NULL END), 0)`
		conditionVars = []interface{}{VideoMetadataStatusSuccess, CurrentVideoMetadataVersion}
	default:
		validCondition = `metric_vm.file_size > 0 AND ((metric_vm.probe_status = ? AND metric_vm.metadata_version >= ?) OR metric_vm.probe_status IN (?, ?))`
		metricExpression = `COALESCE(SUM(CASE WHEN ` + validCondition + ` THEN metric_vm.file_size ELSE 0 END), 0)`
		conditionVars = []interface{}{VideoMetadataStatusSuccess, CurrentVideoMetadataVersion, VideoMetadataStatusFailed, VideoMetadataStatusManual}
	}
	selectVars := append(append([]interface{}{}, conditionVars...), conditionVars...)
	metricSummary := db.Session(&gorm.Session{NewDB: true}).
		Table("resourcesDramaSeries AS metric_ds").
		Select(`metric_ds.resources_id,
			COUNT(metric_ds.id) AS total_files,
			SUM(CASE WHEN `+validCondition+` THEN 1 ELSE 0 END) AS counted_files,
			`+metricExpression+` AS metric_value`, selectVars...).
		Joins("LEFT JOIN resources_video_metadata AS metric_vm ON metric_vm.drama_series_id = metric_ds.id").
		Joins("JOIN resources AS metric_resource ON metric_resource.id = metric_ds.resources_id").
		Where("metric_resource.filesBases_id = ?", filesBasesID).
		Where("metric_resource.mode IN ?", []datatype.E_resourceMode{datatype.E_resourceMode_Movies, datatype.E_resourceMode_VideoLink}).
		Where("COALESCE(metric_ds.video_metadata_excluded, 0) = 0").
		Group("metric_ds.resources_id")

	direction := " ASC"
	if descending {
		direction = " DESC"
	}
	knownMetricCondition := `resources.mode IN ('movies', 'videoLink')
		AND resource_video_metric.total_files > 0
		AND resource_video_metric.counted_files = resource_video_metric.total_files`
	return db.
		Joins("LEFT JOIN (?) AS resource_video_metric ON resource_video_metric.resources_id = resources.id", metricSummary).
		Order("pin_to_top DESC").
		Order("CASE WHEN " + knownMetricCondition + " THEN 0 ELSE 1 END ASC").
		Order("CASE WHEN " + knownMetricCondition + " THEN resource_video_metric.metric_value ELSE NULL END" + direction).
		Order("resources.addTime DESC").
		Order("resources.id ASC")
}

func (Resources) db_random(db *gorm.DB) *gorm.DB {
	if db.Dialector.Name() == "mysql" {
		db = db.Order("RAND()")
	} else if db.Dialector.Name() == "postgres" {
		db = db.Order("RANDOM()")
	} else {
		db = db.Order("RANDOM()")
	}
	return db
}

func (Resources) CoverPosterSlcByFilesBasesID(db *gorm.DB, filesBasesID string) ([]string, error) {
	var coverPosters []string
	err := db.Model(&Resources{}).Where("filesBases_id = ?", filesBasesID).Pluck("coverPoster", &coverPosters).Error
	return coverPosters, err
}

func (Resources) Update(db *gorm.DB, resources *Resources, fields []string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 资源跨库移动时解除原组关系，避免组成员跨库。
		for _, field := range fields {
			if field == "filesBases_id" {
				var previous Resources
				if err := tx.Select("id", "filesBases_id", "association_group_id").First(&previous, "id = ?", resources.ID).Error; err != nil {
					return err
				}
				if previous.FilesBasesID != resources.FilesBasesID && previous.AssociationGroupID != "" {
					if err := (ResourceGroups{}).Remove(tx, previous.FilesBasesID, previous.AssociationGroupID, []string{resources.ID}); err != nil {
						return err
					}
				}
				break
			}
		}
		return tx.Model(resources).Select(fields).Updates(resources).Error
	})
}

// SwapAddTime 交换同一文件库中两个未置顶资源的添加时间。
// 该操作只改变时间排序下的展示位置，不处理置顶顺序。
func (Resources) SwapAddTime(db *gorm.DB, resourceID, otherResourceID string) error {
	if resourceID == "" || otherResourceID == "" || resourceID == otherResourceID {
		return fmt.Errorf("请选择两个不同的资源")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var resources []Resources
		if err := tx.Select("id", "filesBases_id", "pin_to_top", "addTime").
			Where("id IN ?", []string{resourceID, otherResourceID}).Find(&resources).Error; err != nil {
			return err
		}
		if len(resources) != 2 {
			return fmt.Errorf("资源不存在或已被删除")
		}
		byID := make(map[string]Resources, 2)
		for _, resource := range resources {
			byID[resource.ID] = resource
		}
		resource := byID[resourceID]
		otherResource := byID[otherResourceID]
		if resource.FilesBasesID != otherResource.FilesBasesID {
			return fmt.Errorf("只能交换同一文件库资源的添加时间")
		}
		if resource.PinToTop != 0 || otherResource.PinToTop != 0 {
			return fmt.Errorf("置顶资源不能交换添加时间")
		}
		if resource.CreatedAt == nil || otherResource.CreatedAt == nil {
			return fmt.Errorf("资源添加时间为空，无法交换")
		}
		if *resource.CreatedAt == *otherResource.CreatedAt {
			return fmt.Errorf("两个资源的添加时间相同，无法交换")
		}
		if err := tx.Model(&Resources{}).Where("id = ?", resourceID).
			Update("addTime", otherResource.CreatedAt).Error; err != nil {
			return err
		}
		return tx.Model(&Resources{}).Where("id = ?", otherResourceID).
			Update("addTime", resource.CreatedAt).Error
	})
}
func (Resources) Create(db *gorm.DB, resources *Resources) error {
	return db.Create(&resources).Error
}

func (Resources) DeleteById(db *gorm.DB, id string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var previous Resources
		if err := tx.Select("id", "filesBases_id", "association_group_id").Where("id = ?", id).Find(&previous).Error; err != nil {
			return err
		}
		if previous.AssociationGroupID != "" {
			if err := (ResourceGroups{}).Remove(tx, previous.FilesBasesID, previous.AssociationGroupID, []string{id}); err != nil {
				return err
			}
		}
		if err := tx.Where("resource_id = ?", id).Delete(&VideoMoment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("resources_id = ?", id).Delete(&ResourcePlayDaily{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Where("id = ?", id).Delete(&Resources{}).Error
	})
}
func (Resources) DeleteByFilesBasesID(db *gorm.DB, filesBases_id string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		ids := tx.Model(&Resources{}).Select("id").Where("filesBases_id = ?", filesBases_id)
		if err := tx.Where("resource_id IN (?)", ids).Delete(&VideoMoment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("resources_id IN (?)", ids).Delete(&ResourcePlayDaily{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("filesBases_id = ?", filesBases_id).Delete(&Resources{}).Error; err != nil {
			return err
		}
		return tx.Where("filesBases_id = ?", filesBases_id).Delete(&ResourceGroupName{}).Error
	})
}
