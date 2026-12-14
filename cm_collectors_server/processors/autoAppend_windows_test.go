//go:build importstress

package processors

import (
	"cm_collectors_server/core"
	"cm_collectors_server/datatype"
	"cm_collectors_server/internal/importbatch"
	"cm_collectors_server/models"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Run alone because core.Init installs a process-global database.
func TestAutoAppendIntegration(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	t.Chdir(root)
	must(os.WriteFile("config.yaml", []byte("sqlite3:\n  loggerLevel: silent\nsystem:\n  logFilePath: NUL\n"), 0600))
	core.Init()
	db := core.DBS()
	must(models.DB_Init(db))
	pool, e := db.DB()
	must(e)
	defer pool.Close()
	settings, e := (models.VideoMetadataSetting{}).Ensure(db)
	must(e)
	must(db.Model(settings).Update("paused", true).Error)
	InitCronjob()
	defer cronScheduler.Stop()
	lib := core.GenerateUniqueID()
	must(db.Create(&models.FilesBases{ID: lib, Name: "自动追加", Status: true}).Error)
	dir := filepath.Join(root, "New 新片")
	must(os.Mkdir(dir, 0700))
	for _, name := range []string{"01", "02", "10"} {
		must(os.WriteFile(filepath.Join(dir, name+".mp4"), []byte("video"), 0600))
	}
	cfg := datatype.Config_ScanDisk{ScanDiskPaths: []string{root}, VideoSuffixName: []string{"mp4"}, ImportMode: datatype.ImportMode_cover, FolderToSeries: true, FolderToSeriesSortMode: datatype.SeriesSortModeNameDesc, CoverPosterType: -1}
	raw, e := json.Marshal(cfg)
	must(e)
	must(db.Create(&models.FilesBasesSetting{FilesBasesID: lib, ScanDiskJsonData: string(raw)}).Error)
	must((ImportData{}).ScanDiskImportData(lib, filepath.ToSlash(filepath.Join(dir, "01.mp4")), cfg))
	var first models.ResourcesDramaSeries
	must(db.First(&first).Error)
	// Windows 旧记录可能使用原生分隔符和不同大小写。
	must(db.Model(&first).Updates(map[string]any{"sort": 7, "src": filepath.Join(root, "NEW 新片", "01.mp4")}).Error)
	must(db.Model(&models.Resources{}).Where("id = ?", first.ResourcesID).Update("title", "手动标题").Error)
	opt := appendConfig{Paths: []string{dir}, StableSeconds: 10, MaxItems: 2}
	b, e := json.Marshal(opt)
	must(e)
	par := datatype.ReqParam_CreateCronJobs{FilesBasesId: lib, JobsType: datatype.E_cronJobsType_AutoAppend, CronExpression: "0 0 2 * * *", ConfigJsonData: string(b)}
	jobs := CronJobs{}
	// 已存的无效自动任务不能影响后续普通定时任务的注册。
	broken := models.CronJobs{ID: "zz-invalid", FilesBasesId: "other", JobsType: par.JobsType, CronExpression: "broken", ConfigJsonData: par.ConfigJsonData}
	legacy := models.CronJobs{ID: "ordinary", FilesBasesId: lib, JobsType: datatype.E_cronJobsType_Import, CronExpression: "0 0 3 * * *"}
	must(db.Create(&broken).Error)
	must(db.Create(&legacy).Error)
	if err := RestartCronjob(); err != nil || len(cronScheduler.Entries()) != 1 {
		t.Fatalf("ordinary task not registered: %v", err)
	}
	must(jobs.Delete(broken.ID))
	// 模拟数据库拒绝写入，前端不能收到保存成功，也不能丢失原先的库关联。
	must(db.Exec("CREATE TRIGGER reject_cron_update BEFORE UPDATE ON cronJobs WHEN NEW.cron_expression = '0 0 4 * * *' BEGIN SELECT RAISE(ABORT, 'simulated update failure'); END").Error)
	if _, e := jobs.Update(legacy.ID, lib, datatype.E_cronJobsType_Import, "0 0 4 * * *"); e == nil {
		t.Fatal("failed update silently accepted")
	}
	must(db.Exec("DROP TRIGGER reject_cron_update").Error)
	unchanged, e := jobs.InfoByID_DB(db, legacy.ID)
	must(e)
	if unchanged.CronExpression != legacy.CronExpression {
		t.Fatal("failed update changed job")
	}
	job, e := jobs.CreateScoped(par)
	must(e)
	if _, err := jobs.CreateScoped(par); err == nil {
		t.Fatal("duplicate task accepted")
	}
	importbatch.Global.Begin("manual", lib)
	if err := (CronJobsExec{}).ExecuteJob(*job); !errors.Is(err, errBusy) {
		t.Fatal(err)
	}
	importbatch.Global.End("manual")
	must((CronJobsExec{}).ExecuteJob(*job))
	got, e := jobs.InfoByID_DB(db, job.ID)
	must(e)
	var report appendReport
	must(json.Unmarshal([]byte(got.LastExecSummary), &report))
	if report.Episodes != 2 || report.Existing != 1 || report.Created != 0 || !got.LastExecStatus {
		t.Fatalf("%+v", report)
	}
	var rows []models.ResourcesDramaSeries
	must(db.Order("sort ASC").Find(&rows).Error)
	if len(rows) != 3 || rows[0].Sort != 7 || rows[1].Sort != 8 || rows[2].Sort != 9 || filepath.Base(rows[1].Src) != "02.mp4" {
		t.Fatal(rows)
	}
	var resource models.Resources
	must(db.First(&resource, "id = ?", first.ResourcesID).Error)
	if resource.Title != "手动标题" {
		t.Fatal(resource.Title)
	}
	stored, e := (FilesBases{}).Config_ScanDisk(lib)
	must(e)
	if stored.ImportMode != datatype.ImportMode_cover || stored.FolderToSeriesSortMode != datatype.SeriesSortModeNameDesc {
		t.Fatal("changed user config")
	}
	must((CronJobsExec{}).ExecuteJob(*job))
	must(os.WriteFile(filepath.Join(dir, "11.mp4"), []byte("new"), 0600))
	must(jobs.Exec(job.ID))
	if !cronJobExecutions.isRunning(job.ID) {
		t.Fatal("not running")
	}
	// 同配置重复保存不应取消本轮，暂停时则必须停止。
	for i := 0; i < 100 && !autoLibraries.isRunning(lib); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if !autoLibraries.isRunning(lib) {
		t.Fatal("append never started")
	}
	_, e = jobs.UpdateScoped(job.ID, par)
	must(e)
	time.Sleep(100 * time.Millisecond)
	if !cronJobExecutions.isRunning(job.ID) {
		t.Fatal("unchanged settings cancelled run")
	}
	opt.Paused = true
	b, e = json.Marshal(opt)
	must(e)
	par.ConfigJsonData = string(b)
	_, e = jobs.UpdateScoped(job.ID, par)
	must(e)
	for i := 0; i < 100 && cronJobExecutions.isRunning(job.ID); i++ {
		time.Sleep(30 * time.Millisecond)
	}
	if cronJobExecutions.isRunning(job.ID) || jobs.Exec(job.ID) == nil {
		t.Fatal("pause failed")
	}
	got, e = jobs.InfoByID_DB(db, job.ID)
	must(e)
	if got.LastExecError != "" || !got.LastExecStatus {
		t.Fatalf("cancel overwrote previous result: %+v", got)
	}
	opt.Paused = false
	b, e = json.Marshal(opt)
	must(e)
	par.ConfigJsonData = string(b)
	_, e = jobs.UpdateScoped(job.ID, par)
	must(e)
	if len(cronScheduler.Entries()) != 2 {
		t.Fatal("resume failed")
	}
	must(jobs.Delete(job.ID))
	// 新任务首次执行补齐未入库视频，只选子目录，且有一个目录离线。
	more := filepath.Join(root, "other")
	must(os.Mkdir(more, 0700))
	for _, name := range []string{"新电影.mp4", "另一部.mp4"} {
		must(os.WriteFile(filepath.Join(more, name), []byte("video"), 0600))
	}
	opt = appendConfig{Paths: []string{more, filepath.Join(root, "offline")}, StableSeconds: 10, MaxItems: 1}
	b, e = json.Marshal(opt)
	must(e)
	par.ConfigJsonData = string(b)
	job, e = jobs.CreateScoped(par)
	must(e)
	if err := (CronJobsExec{}).ExecuteJob(*job); err == nil {
		t.Fatal("offline directory not reported")
	}
	got, e = jobs.InfoByID_DB(db, job.ID)
	must(e)
	report = appendReport{}
	must(json.Unmarshal([]byte(got.LastExecSummary), &report))
	if report.Created != 1 || report.Deferred != 1 || report.Scanned != 2 || report.Failed != 1 || report.State != "部分成功" {
		t.Fatalf("%+v", report)
	}
	// 仅暂停时应保留上次结果，更换目录后应清空旧结果。
	opt.Paused = true
	b, e = json.Marshal(opt)
	must(e)
	par.ConfigJsonData = string(b)
	paused, e := jobs.UpdateScoped(job.ID, par)
	must(e)
	if paused.LastExecSummary == "" || paused.LastExecAt == nil {
		t.Error("lost history after pause")
	}
	opt.Paths = []string{dir}
	opt.Paused = false
	b, e = json.Marshal(opt)
	must(e)
	par.ConfigJsonData = string(b)
	changed, e := jobs.UpdateScoped(job.ID, par)
	must(e)
	if changed.LastExecSummary != "" || changed.LastExecAt != nil || changed.LastExecError != "" || changed.LastExecStatus {
		t.Error("new scope inherited summary from old directory")
	}
	must(jobs.Delete(job.ID))
	// 原定时覆盖导入仍按库配置执行。单独限定到该目录，避免重导测试库中其他夹具。
	normalDir := filepath.Join(root, "普通导入")
	must(os.Mkdir(normalDir, 0700))
	ordinaryPath := filepath.ToSlash(filepath.Join(normalDir, "原片.mp4"))
	must(os.WriteFile(ordinaryPath, []byte("video"), 0600))
	cfg.ScanDiskPaths = []string{normalDir}
	cfg.ResourceNamingMode = datatype.ResourceNamingModeFileName
	raw, e = json.Marshal(cfg)
	must(e)
	must((ImportData{}).UpdateScanDiskConfig(lib, string(raw)))
	must(jobs.Exec(legacy.ID))
	owners, e := (models.ResourcesDramaSeries{}).ListBySrcInLibrary(db, lib, ordinaryPath)
	must(e)
	if len(*owners) != 1 {
		t.Fatalf("ordinary import: %d records", len(*owners))
	}
	owner := (*owners)[0].ResourcesID
	must(db.Model(&models.Resources{}).Where("id = ?", owner).Update("title", "原有编辑").Error)
	manual := cfg
	manual.ImportMode = datatype.ImportMode_append
	must((ImportData{}).ScanDiskImportData(lib, ordinaryPath, manual))
	checkTitle := func(want string) {
		var record models.Resources
		must(db.First(&record, "id = ?", owner).Error)
		if record.Title != want {
			t.Fatalf("title %q, expected %q", record.Title, want)
		}
	}
	checkTitle("原有编辑")
	must(jobs.Exec(legacy.ID))
	checkTitle("原片")
	owners, e = (models.ResourcesDramaSeries{}).ListBySrcInLibrary(db, lib, ordinaryPath)
	must(e)
	if len(*owners) != 1 {
		t.Fatal("ordinary cover created duplicates")
	}
}
