package backup

import (
	"archive/zip"
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ilm-studio/internal/db"
	"ilm-studio/internal/models"
)

const appVersion = "2.0.0-wails"

type databaseDump struct {
	Manifest models.BackupManifest    `json:"manifest"`
	Tables   map[string][]interface{} `json:"tables"`
}

func CreateSafetySnapshot() string {
	userData, err := db.UserDataDir()
	if err != nil {
		return ""
	}
	backupsDir := filepath.Join(userData, "backups")
	_ = os.MkdirAll(backupsDir, 0755)
	ts := strings.NewReplacer(":", "-", ".", "-").Replace(time.Now().UTC().Format("2006-01-02T15-04-05.000Z"))
	snapshotPath := filepath.Join(backupsDir, "safety-snapshot-before-restore-"+ts+".ilm")

	res := CreateBackup(models.BackupCreateOptions{
		IncludeMedia:    false,
		DestinationPath: &snapshotPath,
	})
	if res.Success && res.FilePath != "" {
		cleanOldSnapshots(backupsDir, 5)
		return res.FilePath
	}
	return ""
}

func cleanOldSnapshots(dir string, maxFiles int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	type item struct {
		name string
		mod  time.Time
	}
	var list []item
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "safety-snapshot-") && strings.HasSuffix(e.Name(), ".ilm") {
			if info, err := e.Info(); err == nil {
				list = append(list, item{name: e.Name(), mod: info.ModTime()})
			}
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].mod.After(list[j].mod) })
	if len(list) > maxFiles {
		for _, old := range list[maxFiles:] {
			_ = os.Remove(filepath.Join(dir, old.name))
		}
	}
}

func queryAllGeneric(d *sql.DB, query string) []interface{} {
	rows, err := d.Query(query)
	if err != nil {
		return []interface{}{}
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return []interface{}{}
	}
	out := make([]interface{}, 0)
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			continue
		}
		rowMap := make(map[string]interface{}, len(cols))
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				rowMap[c] = string(b)
			} else {
				rowMap[c] = vals[i]
			}
		}
		out = append(out, rowMap)
	}
	return out
}

func CreateBackup(opts models.BackupCreateOptions) models.BackupCreateResult {
	if opts.DestinationPath == nil || *opts.DestinationPath == "" {
		return models.BackupCreateResult{Success: false, Error: "Destination path is required"}
	}
	targetPath := *opts.DestinationPath

	userData, err := db.UserDataDir()
	if err != nil {
		return models.BackupCreateResult{Success: false, Error: err.Error()}
	}
	d := db.GetDB()
	if d == nil {
		return models.BackupCreateResult{Success: false, Error: "Database not initialized"}
	}
	_, _ = d.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)

	series := queryAllGeneric(d, `SELECT * FROM series`)
	lectures := queryAllGeneric(d, `SELECT * FROM lectures`)
	notes := queryAllGeneric(d, `SELECT * FROM notes`)
	tags := queryAllGeneric(d, `SELECT * FROM tags`)
	noteTags := queryAllGeneric(d, `SELECT * FROM note_tags`)
	bookmarks := queryAllGeneric(d, `SELECT * FROM bookmarks`)
	pdfComments := queryAllGeneric(d, `SELECT * FROM pdf_comments`)
	chapters := queryAllGeneric(d, `SELECT * FROM chapters`)
	studySessions := queryAllGeneric(d, `SELECT * FROM study_sessions`)
	reviewSchedule := queryAllGeneric(d, `SELECT * FROM review_schedule`)
	settings := queryAllGeneric(d, `SELECT * FROM settings`)

	manifest := models.BackupManifest{
		Version:    1,
		AppName:    "Ilm Studio",
		AppVersion: appVersion,
		CreatedAt:  time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		HasMedia:   opts.IncludeMedia,
		Counts: models.BackupCounts{
			Series:      len(series),
			Lectures:    len(lectures),
			Notes:       len(notes),
			Tags:        len(tags),
			Bookmarks:   len(bookmarks),
			PdfComments: len(pdfComments),
			Chapters:    len(chapters),
			Sessions:    len(studySessions),
		},
	}

	dump := databaseDump{
		Manifest: manifest,
		Tables: map[string][]interface{}{
			"series":          series,
			"lectures":        lectures,
			"notes":           notes,
			"tags":            tags,
			"note_tags":       noteTags,
			"bookmarks":       bookmarks,
			"pdf_comments":    pdfComments,
			"chapters":        chapters,
			"study_sessions":  studySessions,
			"review_schedule": reviewSchedule,
			"settings":        settings,
		},
	}

	_ = os.MkdirAll(filepath.Dir(targetPath), 0755)
	zf, err := os.Create(targetPath)
	if err != nil {
		return models.BackupCreateResult{Success: false, Error: err.Error()}
	}
	zw := zip.NewWriter(zf)

	manifestBytes, _ := json.MarshalIndent(manifest, "", "  ")
	if w, err := zw.Create("manifest.json"); err == nil {
		_, _ = w.Write(manifestBytes)
	}
	dumpBytes, _ := json.MarshalIndent(dump, "", "  ")
	if w, err := zw.Create("database.json"); err == nil {
		_, _ = w.Write(dumpBytes)
	}

	rawDbPath := filepath.Join(userData, "ilm-studio.db")
	if rawBytes, err := os.ReadFile(rawDbPath); err == nil {
		if w, err := zw.Create("ilm-studio.db"); err == nil {
			_, _ = w.Write(rawBytes)
		}
	}

	if opts.IncludeMedia {
		addFolderToZip(zw, filepath.Join(userData, "library", "audio"), "library/audio")
		addFolderToZip(zw, filepath.Join(userData, "library", "pdf"), "library/pdf")
	}

	_ = zw.Close()
	_ = zf.Close()

	var size int64
	if st, err := os.Stat(targetPath); err == nil {
		size = st.Size()
	}

	return models.BackupCreateResult{
		Success:       true,
		FilePath:      targetPath,
		FileSizeBytes: size,
		Manifest:      &manifest,
	}
}

func addFolderToZip(zw *zip.Writer, srcDir, zipPrefix string) {
	if _, err := os.Stat(srcDir); err != nil {
		return
	}
	_ = filepath.Walk(srcDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return nil
		}
		entryName := filepath.ToSlash(filepath.Join(zipPrefix, rel))
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		w, err := zw.Create(entryName)
		if err != nil {
			return nil
		}
		_, _ = io.Copy(w, f)
		return nil
	})
}

func InspectBackup(filePath string) models.BackupInspectResult {
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return models.BackupInspectResult{Success: false, FilePath: filePath, Error: err.Error()}
	}
	defer r.Close()

	for _, f := range r.File {
		if f.Name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				return models.BackupInspectResult{Success: false, FilePath: filePath, Error: err.Error()}
			}
			defer rc.Close()
			var m models.BackupManifest
			if err := json.NewDecoder(rc).Decode(&m); err != nil {
				return models.BackupInspectResult{Success: false, FilePath: filePath, Error: err.Error()}
			}
			return models.BackupInspectResult{Success: true, FilePath: filePath, Manifest: &m}
		}
	}
	return models.BackupInspectResult{Success: false, FilePath: filePath, Error: "Invalid backup file: manifest.json is missing"}
}

func RestoreBackup(opts models.BackupRestoreOptions) models.BackupRestoreResult {
	if _, err := os.Stat(opts.FilePath); err != nil {
		return models.BackupRestoreResult{Success: false, Error: "Backup file does not exist"}
	}

	safetyPath := CreateSafetySnapshot()

	zr, err := zip.OpenReader(opts.FilePath)
	if err != nil {
		return models.BackupRestoreResult{Success: false, Error: err.Error()}
	}
	defer zr.Close()

	var manifestFile, dbJsonFile, rawDbFile *zip.File
	for _, f := range zr.File {
		switch f.Name {
		case "manifest.json":
			manifestFile = f
		case "database.json":
			dbJsonFile = f
		case "ilm-studio.db":
			rawDbFile = f
		}
	}

	if manifestFile == nil && dbJsonFile == nil {
		return models.BackupRestoreResult{Success: false, Error: "Invalid backup archive: missing data"}
	}

	userData, err := db.UserDataDir()
	if err != nil {
		return models.BackupRestoreResult{Success: false, Error: err.Error()}
	}

	if opts.Mode == "clean" {
		if rawDbFile != nil {
			db.Close()
			rc, err := rawDbFile.Open()
			if err == nil {
				b, _ := io.ReadAll(rc)
				_ = rc.Close()
				_ = os.WriteFile(filepath.Join(userData, "ilm-studio.db"), b, 0644)
			}
			_ = db.Reopen()
		} else if dbJsonFile != nil {
			dump := readJsonDump(dbJsonFile)
			if dump != nil {
				_, _ = restoreFromDump(dump, "clean")
			}
		}

		extractMediaEntries(zr.File, userData, true)

		var m models.BackupManifest
		if manifestFile != nil {
			if rc, err := manifestFile.Open(); err == nil {
				_ = json.NewDecoder(rc).Decode(&m)
				_ = rc.Close()
			}
		}
		return models.BackupRestoreResult{
			Success:            true,
			SafetySnapshotPath: safetyPath,
			RestoredCounts: &models.BackupRestoredCounts{
				Series:      m.Counts.Series,
				Lectures:    m.Counts.Lectures,
				Notes:       m.Counts.Notes,
				PdfComments: m.Counts.PdfComments,
			},
		}
	}

	// Merge mode
	if dbJsonFile == nil {
		return models.BackupRestoreResult{Success: false, Error: "Cannot merge: database.json missing in backup"}
	}
	dump := readJsonDump(dbJsonFile)
	if dump == nil {
		return models.BackupRestoreResult{Success: false, Error: "Failed to parse database.json"}
	}
	counts, err := restoreFromDump(dump, "merge")
	if err != nil {
		return models.BackupRestoreResult{Success: false, Error: err.Error()}
	}
	extractMediaEntries(zr.File, userData, false)

	return models.BackupRestoreResult{
		Success:            true,
		SafetySnapshotPath: safetyPath,
		RestoredCounts:     &counts,
	}
}

func readJsonDump(f *zip.File) map[string][]map[string]interface{} {
	rc, err := f.Open()
	if err != nil {
		return nil
	}
	defer rc.Close()
	var parsed struct {
		Tables map[string][]map[string]interface{} `json:"tables"`
	}
	if err := json.NewDecoder(rc).Decode(&parsed); err != nil {
		return nil
	}
	return parsed.Tables
}

func extractMediaEntries(files []*zip.File, userData string, overwrite bool) {
	for _, f := range files {
		if f.FileInfo().IsDir() {
			continue
		}
		if !strings.HasPrefix(f.Name, "library/audio/") && !strings.HasPrefix(f.Name, "library/pdf/") {
			continue
		}
		cleanRel := filepath.Clean(filepath.FromSlash(f.Name))
		if strings.HasPrefix(cleanRel, "..") {
			continue
		}
		target := filepath.Join(userData, cleanRel)
		if !overwrite {
			if _, err := os.Stat(target); err == nil {
				continue
			}
		}
		_ = os.MkdirAll(filepath.Dir(target), 0755)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		out, err := os.Create(target)
		if err == nil {
			_, _ = io.Copy(out, rc)
			_ = out.Close()
		}
		_ = rc.Close()
	}
}

func restoreFromDump(t map[string][]map[string]interface{}, mode string) (models.BackupRestoredCounts, error) {
	counts := models.BackupRestoredCounts{}
	d := db.GetDB()
	tx, err := d.Begin()
	if err != nil {
		return counts, err
	}

	if mode == "clean" {
		for _, tbl := range []string{"note_tags", "tags", "notes", "bookmarks", "pdf_comments", "chapters", "study_sessions", "review_schedule", "lectures", "series"} {
			_, _ = tx.Exec("DELETE FROM " + tbl)
		}
	}

	for _, r := range t["series"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO series (id, title, scholar, topic, description, totalLectures, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r["id"], r["title"], r["scholar"], r["topic"], r["description"], r["totalLectures"], r["createdAt"], r["updatedAt"])
		counts.Series++
	}
	for _, r := range t["lectures"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO lectures (id, seriesId, title, orderIndex, audioPath, pdfPath, isCopied, duration, lastPosition, completionPct, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			r["id"], r["seriesId"], r["title"], r["orderIndex"], r["audioPath"], r["pdfPath"], r["isCopied"], r["duration"], r["lastPosition"], r["completionPct"], r["createdAt"], r["updatedAt"])
		counts.Lectures++
	}
	for _, r := range t["notes"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO notes (id, lectureId, content, audioTimestamp, pdfPage, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r["id"], r["lectureId"], r["content"], r["audioTimestamp"], r["pdfPage"], r["createdAt"], r["updatedAt"])
		counts.Notes++
	}
	for _, r := range t["tags"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO tags (id, name, category) VALUES (?, ?, ?)`, r["id"], r["name"], r["category"])
	}
	for _, r := range t["note_tags"] {
		_, _ = tx.Exec(`INSERT OR IGNORE INTO note_tags (noteId, tagId) VALUES (?, ?)`, r["noteId"], r["tagId"])
	}
	for _, r := range t["bookmarks"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO bookmarks (id, lectureId, type, position, label, note, createdAt) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			r["id"], r["lectureId"], r["type"], r["position"], r["label"], r["note"], r["createdAt"])
	}
	for _, r := range t["pdf_comments"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO pdf_comments (id, pdfPath, lectureId, page, xPct, yPct, content, color, fontStyle, drawingData, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			r["id"], r["pdfPath"], r["lectureId"], r["page"], r["xPct"], r["yPct"], r["content"], r["color"], r["fontStyle"], r["drawingData"], r["createdAt"], r["updatedAt"])
		counts.PdfComments++
	}
	for _, r := range t["chapters"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO chapters (id, lectureId, startTime, title, createdAt) VALUES (?, ?, ?, ?, ?)`,
			r["id"], r["lectureId"], r["startTime"], r["title"], r["createdAt"])
	}
	for _, r := range t["study_sessions"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO study_sessions (id, lectureId, startTime, endTime, duration) VALUES (?, ?, ?, ?, ?)`,
			r["id"], r["lectureId"], r["startTime"], r["endTime"], r["duration"])
	}
	for _, r := range t["review_schedule"] {
		_, _ = tx.Exec(`INSERT OR REPLACE INTO review_schedule (id, lectureId, nextReviewDate, intervalDays) VALUES (?, ?, ?, ?)`,
			r["id"], r["lectureId"], r["nextReviewDate"], r["intervalDays"])
	}

	if err := tx.Commit(); err != nil {
		return counts, err
	}
	return counts, nil
}
