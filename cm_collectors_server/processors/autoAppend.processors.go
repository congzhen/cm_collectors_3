package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/internal/importbatch"
	"cm_collectors_server/internal/maintenance"
	"cm_collectors_server/models"
	"cm_collectors_server/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

type appendConfig struct {
	Paths         []string `json:"paths"`
	StableSeconds int      `json:"stableSeconds"`
	MaxItems      int      `json:"maxItems"`
	Paused        bool     `json:"paused"`
}

func parseAppend(raw string) (appendConfig, error) {
	var cfg appendConfig
	if json.Unmarshal([]byte(raw), &cfg) != nil || len(cfg.Paths) == 0 || cfg.MaxItems < 1 || cfg.MaxItems > 10000 || cfg.StableSeconds < 10 || cfg.StableSeconds > 600 {
		return cfg, errors.New("请选择扫描目录，稳定时间须为 10–600 秒，每轮上限为 1–10000")
	}
	return cfg, nil
}

func pathKey(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		p = strings.ToLower(p)
	}
	return p
}

func within(root, p string) bool {
	if !filepath.IsAbs(root) || !filepath.IsAbs(p) {
		return false
	}
	rel, err := filepath.Rel(root, p)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func allowedRoot(roots []string, p string) string {
	best := ""
	for _, root := range roots {
		if within(root, p) && len(filepath.Clean(root)) > len(best) {
			best = filepath.Clean(root)
		}
	}
	return best
}

// 同时校验配置路径和磁盘实际路径，避免通过目录链接走出授权范围。
func checkAppendPath(root, p string) error {
	if !within(root, p) {
		return errors.New("目录不属于本库导入范围")
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	realPath, err := filepath.EvalSymlinks(p)
	if err != nil {
		return err
	}
	if !within(realRoot, realPath) {
		return errors.New("目录链接超出本库导入范围")
	}
	return nil
}

func appendLibrary(id string) (datatype.Config_ScanDisk, error) {
	var lib models.FilesBases
	if err := core.DBS().Select("id", "status").Where("id = ?", id).First(&lib).Error; err != nil || !lib.Status {
		return datatype.Config_ScanDisk{}, errors.New("文件库不存在或已停用")
	}
	cfg, err := (FilesBases{}).Config_ScanDisk(id)
	if err != nil || len(cfg.ScanDiskPaths) == 0 || len(cfg.VideoSuffixName) == 0 {
		return cfg, errors.New("请先保存本库的扫描目录及视频后缀")
	}
	cfg.ImportMode = datatype.ImportMode_append
	cfg.FolderToSeriesSort = false
	cfg.FolderToSeriesSortMode = datatype.SeriesSortModeKeep
	return cfg, nil
}

func validAppendPeriod(expr string) bool {
	switch expr {
	case "0 */5 * * * *", "0 */10 * * * *", "0 */30 * * * *", "0 0 * * * *", "0 0 */6 * * *", "0 0 2 * * *":
		return true
	}
	return false
}

func validateAppend(id string, p datatype.ReqParam_CreateCronJobs) error {
	if p.JobsType != datatype.E_cronJobsType_AutoAppend {
		return nil
	}
	if !validAppendPeriod(p.CronExpression) {
		return errors.New("请选择有效的自动追加周期，最短 5 分钟")
	}
	cfg, err := parseAppend(p.ConfigJsonData)
	if err != nil {
		return err
	}
	libID := firstString(p.FilesBasesIds)
	var n int64
	if err := core.DBS().Model(&models.CronJobs{}).Where("filesBases_id = ? AND jobs_type = ? AND id <> ?", libID, p.JobsType, id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return errors.New("该文件库已有自动追加任务，请编辑原任务")
	}
	// 即使原目录离线或被撤销，也允许暂停原任务。
	if cfg.Paused && id != "" {
		var old models.CronJobs
		if core.DBS().Where("id = ? AND filesBases_id = ? AND jobs_type = ?", id, libID, p.JobsType).First(&old).Error == nil {
			prev, e := parseAppend(old.ConfigJsonData)
			if e == nil && slices.Equal(prev.Paths, cfg.Paths) {
				return nil
			}
		}
	}
	lib, err := appendLibrary(libID)
	if err != nil {
		return err
	}
	for _, p := range cfg.Paths {
		if allowedRoot(lib.ScanDiskPaths, p) == "" {
			return fmt.Errorf("目录不在本库导入范围内，请重新选择 %s", p)
		}
	}
	return nil
}

type appendAttempt struct {
	check            func() error
	created, episode bool
}

var errAmbiguous = errors.New("找到多个可合并资源，请手动确认")
var errUnstable = errors.New("文件仍在变化")
var errBusy = errors.New("同库正在导入，本轮让行")
var errChanged = errors.New("任务或文件库配置已变更")

// Windows 旧库可能混用反斜杠与正斜杠。SQL 仅缩小范围，最终用与扫描
// 去重相同的路径键判断，不让 LIKE 通配符或相邻目录影响剧集归属。
func appendDirectorySeries(library, dir string) (*[]models.DramaSeriesWithResource, error) {
	var items []models.DramaSeriesWithResource
	query := core.DBS().Table("resourcesDramaSeries AS d").
		Joins("JOIN resources AS r ON r.id = d.resources_id").
		Select("d.id,d.resources_id,d.src,r.title").Where("r.filesBases_id = ?", library)
	prefix := strings.TrimSuffix(filepath.ToSlash(dir), "/") + "/%"
	if runtime.GOOS == "windows" {
		query = query.Where("LOWER(REPLACE(d.src, ?, '/')) LIKE LOWER(?)", "\\", prefix)
	} else {
		query = query.Where("d.src LIKE ?", prefix)
	}
	if err := query.Find(&items).Error; err != nil {
		return nil, err
	}
	key := pathKey(dir)
	matched := items[:0]
	for _, item := range items {
		if pathKey(filepath.Dir(item.Src)) == key {
			matched = append(matched, item)
		}
	}
	return &matched, nil
}

func autoSeriesTarget(items []models.DramaSeriesWithResource, name string, folder bool) (*[]models.DramaSeriesWithResource, error) {
	groups := map[string][]models.DramaSeriesWithResource{}
	for _, item := range items {
		groups[item.ResourcesID] = append(groups[item.ResourcesID], item)
	}
	var match []models.DramaSeriesWithResource
	for _, group := range groups {
		if !folder && len(*(ImportData{}).filterSimilarNameDramaSeries(&group, name)) == 0 {
			continue
		}
		if len(match) > 0 {
			return nil, errAmbiguous
		}
		match = group
	}
	return &match, nil
}

type appendReport struct {
	State    string   `json:"state"`
	Scanned  int      `json:"scanned"`
	Existing int      `json:"existing"`
	Created  int      `json:"created"`
	Episodes int      `json:"episodes"`
	Waiting  int      `json:"waiting"`
	Deferred int      `json:"deferred"`
	Failed   int      `json:"failed"`
	Warnings int      `json:"warnings"`
	Issues   []string `json:"issues,omitempty"`
}

func (r *appendReport) issue(p string, err error) {
	r.Failed++
	if len(r.Issues) < 5 {
		r.Issues = append(r.Issues, p+" · "+err.Error())
	}
}

type appendFile struct {
	root string
	info fs.FileInfo
}

func (f appendFile) check(p string) error {
	if err := checkAppendPath(f.root, p); err != nil {
		return err
	}
	if _, err := os.Lstat(p + ".aria2"); err == nil {
		return errUnstable
	} else if !os.IsNotExist(err) {
		return err
	}
	now, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !now.Mode().IsRegular() || now.Size() <= 0 || now.Size() != f.info.Size() || !now.ModTime().Equal(f.info.ModTime()) || !os.SameFile(f.info, now) {
		return errUnstable
	}
	return nil
}

func pendingDownload(path string) bool {
	stem := strings.ToLower(strings.TrimSuffix(path, filepath.Ext(path)))
	for _, suffix := range []string{".tmp", ".part", ".partial", ".download", ".crdownload", ".!qb", ".aria2"} {
		if strings.HasSuffix(stem, suffix) {
			return true
		}
	}
	return false
}

func scanAppend(ctx context.Context, lib datatype.Config_ScanDisk, paths []string, known map[string]bool, r *appendReport) (map[string]appendFile, error) {
	exts := map[string]bool{}
	for _, ext := range lib.VideoSuffixName {
		exts["."+strings.TrimPrefix(strings.ToLower(ext), ".")] = true
	}
	files := map[string]appendFile{}
	seen := map[string]bool{}
	for _, p := range paths {
		root := allowedRoot(lib.ScanDiskPaths, p)
		if err := checkAppendPath(root, p); err != nil {
			r.issue(p, err)
			continue
		}
		err := filepath.WalkDir(filepath.Clean(p), func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				r.issue(path, err)
				return nil
			}
			key := pathKey(path)
			if seen[key] {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				seen[key] = true
				if key != pathKey(p) && strings.HasPrefix(d.Name(), ".") {
					return fs.SkipDir
				}
				return nil
			}
			if key == pathKey(p) {
				return errors.New("请选择普通目录，不能是文件或链接")
			}
			if !d.Type().IsRegular() || strings.HasPrefix(d.Name(), ".") || !exts[strings.ToLower(filepath.Ext(path))] {
				return nil
			}
			seen[key] = true
			r.Scanned++
			if known[key] {
				r.Existing++
				return nil
			}
			info, e := d.Info()
			if e != nil {
				r.issue(path, e)
				return nil
			}
			if info.Size() == 0 || pendingDownload(path) {
				r.Waiting++
				return nil
			}
			files[filepath.ToSlash(path)] = appendFile{root, info}
			return nil
		})
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			r.issue(p, err)
		}
	}
	return files, nil
}

// 每个进程只允许同库一个自动任务，普通导入不等待自动扫描。
var autoLibraries = newCronJobExecutionRegistry()
var appendScans = newCronJobExecutionRegistry()
var appendFailures sync.Map // job id -> map[path]time.Time
var appendCancels sync.Map

func stopAppend(id string) {
	if f, ok := appendCancels.Load(id); ok {
		f.(context.CancelFunc)()
	}
	appendFailures.Delete(id)
}

func importBusy(id string) bool {
	return importbatch.Global.ActiveLibrary(id)
}

func currentAppend(job models.CronJobs, initial datatype.Config_ScanDisk) error {
	if maintenance.Paused() {
		return maintenance.ErrPaused
	}
	if importBusy(job.FilesBasesId) {
		return errBusy
	}
	var row models.CronJobs
	if core.DBS().Where("id = ?", job.ID).First(&row).Error != nil || row.JobsType != job.JobsType || row.FilesBasesId != job.FilesBasesId || row.ConfigJsonData != job.ConfigJsonData || row.CronExpression != job.CronExpression {
		return errChanged
	}
	now, err := appendLibrary(job.FilesBasesId)
	if err != nil || !reflect.DeepEqual(now, initial) {
		return errChanged
	}
	return nil
}

// 系统调用在断开的网络共享上可能阻塞。超时后仅遗留只读扫描，
// 该库在旧扫描返回前不再创建新的扫描协程。
func boundedScan(ctx context.Context, id string, lib datatype.Config_ScanDisk, paths []string, known map[string]bool, r *appendReport) (map[string]appendFile, error) {
	if !appendScans.tryStart(id) {
		return nil, errors.New("上次目录扫描仍在等待磁盘响应")
	}
	scanCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	done := make(chan struct{})
	var files map[string]appendFile
	var report appendReport
	var err error
	go func() {
		defer close(done)
		defer appendScans.finish(id)
		defer func() {
			if v := recover(); v != nil {
				err = fmt.Errorf("扫描目录失败：%v", v)
			}
		}()
		files, err = scanAppend(scanCtx, lib, paths, known, &report)
	}()
	select {
	case <-scanCtx.Done():
		return nil, scanCtx.Err()
	case <-done:
		*r = report
		return files, err
	}
}

// 新文件按自然顺序优先，失败文件按上次尝试时间排到队尾。
// 不按固定小时数解禁，避免每日任务的小配额被同几条坏文件轮流占满。
func orderAppendPaths(paths []string, failures map[string]time.Time) {
	utils.SortFilesByOrder(paths, utils.FileNameAsc)
	if len(failures) > 0 {
		slices.SortStableFunc(paths, func(a, b string) int { return failures[a].Compare(failures[b]) })
	}
}

func runAppend(ctx context.Context, job models.CronJobs, r *appendReport) error {
	cfg, err := parseAppend(job.ConfigJsonData)
	if err != nil {
		return err
	}
	if cfg.Paused {
		return errors.New("自动追加任务已暂停")
	}
	id := job.FilesBasesId
	if !autoLibraries.tryStart(id) {
		return errBusy
	}
	defer autoLibraries.finish(id)
	lib, err := appendLibrary(id)
	if err != nil {
		return err
	}
	if err = currentAppend(job, lib); err != nil {
		return err
	}
	var existing []string
	if err := core.DBS().Table("resourcesDramaSeries AS d").Joins("JOIN resources AS r ON r.id = d.resources_id").Where("r.filesBases_id = ?", id).Pluck("d.src", &existing).Error; err != nil {
		return err
	}
	known := make(map[string]bool, len(existing))
	for _, p := range existing {
		known[pathKey(p)] = true
	}
	files, err := boundedScan(ctx, id, lib, cfg.Paths, known, r)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		appendFailures.Delete(job.ID)
		return nil
	}
	paths := make([]string, 0, len(files))
	failed := map[string]time.Time{}
	if v, ok := appendFailures.LoadAndDelete(job.ID); ok {
		for p, stamp := range v.(map[string]time.Time) {
			if _, present := files[p]; present {
				failed[p] = stamp
			}
		}
	}
	for p := range files {
		paths = append(paths, p)
	}
	orderAppendPaths(paths, failed)
	defer func() {
		if len(failed) > 0 && ctx.Err() == nil {
			appendFailures.Store(job.ID, failed)
		}
	}()
	timer := time.NewTimer(time.Duration(cfg.StableSeconds) * time.Second)
	defer timer.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
observe:
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			if maintenance.Paused() {
				return maintenance.ErrPaused
			}
			if importBusy(id) {
				return errBusy
			}
		case <-timer.C:
			break observe
		}
	}
	if err = currentAppend(job, lib); err != nil {
		return err
	}
	// 仅在实际导入时占用备份保护，扫描和观察不占用。
	var release func()
	defer func() {
		if release != nil {
			release()
		}
	}()
	attempts := 0
	for i, p := range paths {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if maintenance.Paused() {
			return maintenance.ErrPaused
		}
		if importBusy(id) {
			return errBusy
		}
		if attempts >= cfg.MaxItems {
			r.Deferred += len(paths) - i
			break
		}
		f := files[p]
		if err := f.check(p); err != nil {
			if errors.Is(err, errUnstable) {
				r.Waiting++
			} else {
				r.issue(p, err)
			}
			continue
		}
		if release == nil {
			release = importbatch.Global.Hold()
		}
		attempts++
		delete(failed, p)
		attempt := appendAttempt{check: func() error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err := currentAppend(job, lib); err != nil {
				return err
			}
			return f.check(p)
		}}
		var warnings []string
		one, cancel := context.WithTimeout(ctx, 60*time.Second)
		err = (ImportData{ctx: one, warnings: &warnings, auto: &attempt}).ScanDiskImportData(id, p, lib)
		cancel()
		r.Warnings += len(warnings)
		switch {
		case errors.Is(err, errBusy), errors.Is(err, errChanged), errors.Is(err, maintenance.ErrPaused):
			return err
		case errors.Is(err, errUnstable):
			r.Waiting++
		case err != nil:
			r.issue(p, err)
			// 先让后续文件有机会入库，不让同一批坏文件永远占满配额。
			failed[p] = time.Now()
		case attempt.episode:
			r.Episodes++
		case attempt.created:
			r.Created++
		default:
			r.Existing++
		}
	}

	return nil
}

func executeAppend(job models.CronJobs) (err error) {
	var r appendReport
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	appendCancels.Store(job.ID, cancel)
	defer appendCancels.Delete(job.ID)
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("自动追加异常：%v", v)
		}
		// 修改、暂停或删除发出的取消信号不能覆盖最近一次有效结果。
		if errors.Is(ctx.Err(), context.Canceled) {
			return
		}
		switch {
		case errors.Is(err, errBusy):
			r.State = "本轮让行"
		case err != nil:
			r.State = "执行失败"
		case r.Failed > 0:
			r.State = "部分成功"
			if r.Created+r.Episodes+r.Existing == 0 {
				r.State = "执行失败"
			}
			err = fmt.Errorf("%s，%d 项异常", r.State, r.Failed)
		case r.Created+r.Episodes > 0:
			r.State = "执行成功"
		case r.Waiting > 0:
			r.State = "等待文件稳定"
		case r.Deferred > 0:
			r.State = "等待重试"
		default:
			r.State = "无新增文件"
		}
		summary, _ := json.Marshal(r)
		msg := ""
		if err != nil && !errors.Is(err, errBusy) {
			text := []rune(err.Error())
			msg = string(text[:min(200, len(text))])
		}
		at := datatype.CustomTime(core.TimeNow())
		dbErr := core.DBS().Model(&models.CronJobs{}).Where("id = ? AND jobs_type = ? AND config_json_data = ? AND filesBases_id = ? AND cron_expression = ?", job.ID, job.JobsType, job.ConfigJsonData, job.FilesBasesId, job.CronExpression).Updates(map[string]any{"last_exec_summary": string(summary), "last_exec_status": err == nil || errors.Is(err, errBusy), "last_exec_error": msg, "last_exec_at": &at}).Error
		if dbErr != nil {
			err = dbErr
		}
	}()
	return runAppend(ctx, job, &r)
}
