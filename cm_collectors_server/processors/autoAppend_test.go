package processors

import (
	"cm_collectors_server/datatype"
	"cm_collectors_server/models"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAutoAppendDirectoryScope(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "中文 子目录")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"", ".", root + "2", filepath.Join(root, "..", "other")} {
		if within(root, p) {
			t.Errorf("accepted %q", p)
		}
	}
	if !within(root, sub) || !within(root, root) {
		t.Fatal("allowed path rejected")
	}
	for _, name := range []string{"1.MP4", "2.part.mp4", "3.mp4", "4.mkv", "5.mp4.tmp", ".6.mp4", "7.mp4", "7.mp4.aria2"} {
		data := []byte("video")
		if name == "3.mp4" {
			data = nil
		}
		if err := os.WriteFile(filepath.Join(sub, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var r appendReport
	cfg := datatype.Config_ScanDisk{ScanDiskPaths: []string{root}, VideoSuffixName: []string{"mp4"}}
	files, err := scanAppend(context.Background(), cfg, []string{filepath.Join(root, "offline"), sub, root, root + "2"}, nil, &r)
	if err != nil || len(files) != 2 || r.Failed != 2 || r.Scanned != 4 || r.Waiting != 2 {
		t.Fatal(err, r, len(files))
	}
	p := filepath.ToSlash(filepath.Join(sub, "1.MP4"))
	if err := files[p].check(p); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("video longer"), 0600); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(files[p].check(p), errUnstable) {
		t.Fatal("growing file accepted")
	}
	p = filepath.ToSlash(filepath.Join(sub, "7.mp4"))
	if !errors.Is(files[p].check(p), errUnstable) {
		t.Fatal("aria2 download accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := scanAppend(ctx, cfg, []string{root}, nil, &r); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestAutoAppendEscapingLink(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(root, "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Skip(err)
	}
	if checkAppendPath(root, link) == nil {
		t.Fatal("followed link outside configured root")
	}
}

func TestAutoAppendAmbiguousTarget(t *testing.T) {
	items := []models.DramaSeriesWithResource{{ResourcesID: "one", Src: "01.mp4"}, {ResourcesID: "two", Src: "02.mp4"}}
	for _, folder := range []bool{false, true} {
		if _, err := autoSeriesTarget(items, "03", folder); !errors.Is(err, errAmbiguous) {
			t.Fatal(folder, err)
		}
	}
	items[1].ResourcesID = "one"
	if got, err := autoSeriesTarget(items, "03", true); err != nil || len(*got) != 2 {
		t.Fatal(got, err)
	}
}

func TestAutoAppendRejectsIncompleteSettings(t *testing.T) {
	for _, s := range []string{"", "{}", `{"paths":[],"stableSeconds":60,"maxItems":100}`, `{"paths":["A"],"stableSeconds":0,"maxItems":100}`, `{"paths":["A"],"stableSeconds":60,"maxItems":0}`} {
		if _, err := parseAppend(s); err == nil {
			t.Fatal(s)
		}
	}
	if err := validateAppend("", datatype.ReqParam_CreateCronJobs{JobsType: datatype.E_cronJobsType_AutoAppend, CronExpression: "* * * * * *"}); err == nil {
		t.Fatal("accepted every second")
	}
}

func TestAutoAppendFailureOrder(t *testing.T) {
	paths := []string{"01.mp4", "02.mp4", "10.mp4", "03.mp4"}
	failures := map[string]time.Time{"01.mp4": time.Unix(10, 0), "02.mp4": time.Unix(20, 0)}
	orderAppendPaths(paths, failures)
	if paths[0] != "03.mp4" || paths[1] != "10.mp4" || paths[2] != "01.mp4" || paths[3] != "02.mp4" {
		t.Fatal(paths)
	}
	failures["01.mp4"] = time.Unix(30, 0)
	orderAppendPaths(paths, failures)
	if paths[2] != "02.mp4" {
		t.Fatal(paths)
	}
}

func TestAutoAppendSameSizeReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "movie.mp4")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(path, []byte("old"), 0600))
	cfg := datatype.Config_ScanDisk{ScanDiskPaths: []string{dir}, VideoSuffixName: []string{"mp4"}}
	files, e := scanAppend(context.Background(), cfg, []string{dir}, nil, &appendReport{})
	must(e)
	snapshot := files[filepath.ToSlash(path)]
	stamp := snapshot.info.ModTime()
	must(os.Rename(path, path+".old"))
	must(os.WriteFile(path, []byte("new"), 0600))
	must(os.Chtimes(path, stamp, stamp))
	if !errors.Is(snapshot.check(path), errUnstable) {
		t.Error("same-size replacement accepted during stability check")
	}
}
