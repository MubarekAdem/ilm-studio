package db_test

import (
	"os"
	"path/filepath"
	"testing"

	"ilm-studio/internal/backup"
	"ilm-studio/internal/db"
	"ilm-studio/internal/media"
	"ilm-studio/internal/models"
	"ilm-studio/internal/quran"
	"net/http"
)

func TestBackendParity(t *testing.T) {
	tmpAppData := t.TempDir()
	t.Setenv("APPDATA", tmpAppData)
	t.Setenv("HOME", tmpAppData)
	t.Setenv("XDG_CONFIG_HOME", tmpAppData)

	if err := db.Init(); err != nil {
		t.Fatalf("db.Init failed: %v", err)
	}
	defer db.Close()

	// 1. Series & Lectures
	s, err := db.CreateSeries(models.Series{Title: "Riyad", Scholar: "Imam Nawawi", Topic: "Hadith"})
	if err != nil || s.ID == "" {
		t.Fatalf("CreateSeries failed: %v", err)
	}
	l, err := db.CreateLecture(models.Lecture{SeriesID: &s.ID, Title: "Lesson 1", OrderIndex: 1})
	if err != nil || l.ID == "" {
		t.Fatalf("CreateLecture failed: %v", err)
	}

	// 2. Notes & Tags
	n, err := db.CreateNote(models.Note{LectureID: l.ID, Content: `{"type":"doc"}`})
	if err != nil || n.ID == "" {
		t.Fatalf("CreateNote failed: %v", err)
	}
	tag, err := db.CreateTag(models.Tag{Name: "Fiqh", Category: "topic"})
	if err != nil {
		t.Fatalf("CreateTag failed: %v", err)
	}
	if ok, err := db.AddNoteTag(n.ID, tag.ID); err != nil || !ok {
		t.Fatalf("AddNoteTag failed: %v", err)
	}

	// 3. PDF Comments with stable ID
	c, err := db.CreatePdfComment(models.PdfComment{
		ID:        "stable-comment-1",
		PdfPath:   "/tmp/book.pdf",
		LectureID: &l.ID,
		Page:      36,
		XPct:      42.5,
		YPct:      55.0,
		Content:   "Test comment",
	})
	if err != nil || c.ID != "stable-comment-1" {
		t.Fatalf("CreatePdfComment failed: %v, got id=%s", err, c.ID)
	}
	updated, err := db.UpdatePdfComment(c.ID, map[string]interface{}{"content": "Updated note"})
	if err != nil || updated == nil || updated.Content != "Updated note" {
		t.Fatalf("UpdatePdfComment failed: %v", err)
	}

	// 4. Stats & Search
	stats, err := db.GetStats()
	if err != nil || stats.TotalSeries != 1 || stats.TotalLectures != 1 {
		t.Fatalf("GetStats unexpected: %+v, err=%v", stats, err)
	}
	res, err := db.SearchLibrary("Riyad")
	if err != nil || len(res) == 0 {
		t.Fatalf("SearchLibrary failed: %v", err)
	}

	// 5. Backup & Restore
	backupFile := filepath.Join(t.TempDir(), "test.ilm")
	bRes := backup.CreateBackup(models.BackupCreateOptions{
		IncludeMedia:    false,
		DestinationPath: &backupFile,
	})
	if !bRes.Success || bRes.Manifest == nil || bRes.Manifest.Counts.PdfComments != 1 {
		t.Fatalf("CreateBackup failed: %+v", bRes)
	}
	insp := backup.InspectBackup(backupFile)
	if !insp.Success || insp.Manifest.Counts.Lectures != 1 {
		t.Fatalf("InspectBackup failed: %+v", insp)
	}
	rRes := backup.RestoreBackup(models.BackupRestoreOptions{
		FilePath: backupFile,
		Mode:     "merge",
	})
	if !rRes.Success {
		t.Fatalf("RestoreBackup failed: %+v", rRes)
	}

	// 6. Media Server HTTP 206 Byte-Range streaming
	sampleAudio := filepath.Join(t.TempDir(), "sample.mp3")
	_ = os.WriteFile(sampleAudio, []byte("0123456789ABCDEF"), 0644)
	baseURL, err := media.StartServer()
	if err != nil {
		t.Fatalf("media.StartServer failed: %v", err)
	}
	defer media.StopServer()

	req, _ := http.NewRequest("GET", baseURL+"/stream?path="+sampleAudio, nil)
	req.Header.Set("Range", "bytes=0-4")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("HTTP range request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content, got %d", resp.StatusCode)
	}

	// 7. Quran DB
	quranBytes, err := os.ReadFile(filepath.Join("..", "..", "assets", "quran.db"))
	if err != nil {
		t.Fatalf("failed reading assets/quran.db: %v", err)
	}
	if err := quran.Init(quranBytes); err != nil {
		t.Fatalf("quran.Init failed: %v", err)
	}
	defer quran.Close()
	surahs, err := quran.GetSurahs()
	if err != nil || len(surahs) != 114 {
		t.Fatalf("expected 114 surahs, got %d (err=%v)", len(surahs), err)
	}
	ayah, err := quran.GetAyah("2:255")
	if err != nil || ayah == nil || ayah.VerseKey != "2:255" {
		t.Fatalf("GetAyah(2:255) failed: %+v (err=%v)", ayah, err)
	}
}
