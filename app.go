package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"ilm-studio/internal/backup"
	"ilm-studio/internal/db"
	"ilm-studio/internal/media"
	"ilm-studio/internal/models"
	"ilm-studio/internal/quran"
	"ilm-studio/internal/reminders"
	"ilm-studio/internal/tray"
)

type App struct {
	ctx        context.Context
	isQuitting atomic.Bool
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	if err := db.Init(); err != nil {
		fmt.Println("Failed to init database:", err)
	}
	if err := quran.Init(embeddedQuranDB); err != nil {
		fmt.Println("Failed to init quran database:", err)
	}
	if _, err := media.StartServer(); err != nil {
		fmt.Println("Failed to start media server:", err)
	}

	reminders.InitIcon(embeddedIconPNG)
	tray.Start(embeddedIconICO, embeddedIconPNG, func() {
		if a.ctx != nil {
			runtime.WindowUnminimise(a.ctx)
			runtime.WindowShow(a.ctx)
		}
	}, func() {
		a.isQuitting.Store(true)
		if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	})

	reminders.StartChromeMonitor()
	go func() {
		time.Sleep(2 * time.Second)
		reminders.TriggerLaunchReminder()
	}()
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.isQuitting.Load() {
		return false
	}
	settings, err := db.GetSettings()
	if err == nil && settings.MinimizeToTrayEnabled {
		runtime.WindowHide(ctx)
		return true
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	reminders.StopChromeMonitor()
	tray.Stop()
	media.StopServer()
	quran.Close()
	db.Close()
}

// ── Series ──────────────────────────────────────────────────────────────

func (a *App) GetAllSeries() ([]models.Series, error) {
	return db.GetAllSeries()
}

func (a *App) CreateSeries(data models.Series) (models.Series, error) {
	return db.CreateSeries(data)
}

func (a *App) UpdateSeries(id string, data map[string]interface{}) (*models.Series, error) {
	return db.UpdateSeries(id, data)
}

func (a *App) DeleteSeries(id string) (bool, error) {
	return db.DeleteSeries(id)
}

// ── Lectures ────────────────────────────────────────────────────────────

func (a *App) GetLectures(seriesId string) ([]models.Lecture, error) {
	return db.GetLectures(seriesId)
}

func (a *App) GetLecture(id string) (*models.Lecture, error) {
	return db.GetLecture(id)
}

func (a *App) CreateLecture(data models.Lecture) (models.Lecture, error) {
	return db.CreateLecture(data)
}

func (a *App) UpdateLecture(id string, data map[string]interface{}) (*models.Lecture, error) {
	return db.UpdateLecture(id, data)
}

func (a *App) DeleteLecture(id string) (bool, error) {
	return db.DeleteLecture(id)
}

// ── Notes ───────────────────────────────────────────────────────────────

func (a *App) GetNotes(lectureId string) ([]models.Note, error) {
	return db.GetNotes(lectureId)
}

func (a *App) CreateNote(data models.Note) (models.Note, error) {
	return db.CreateNote(data)
}

func (a *App) UpdateNote(id string, data map[string]interface{}) (*models.Note, error) {
	return db.UpdateNote(id, data)
}

func (a *App) DeleteNote(id string) (bool, error) {
	return db.DeleteNote(id)
}

// ── Tags ────────────────────────────────────────────────────────────────

func (a *App) GetAllTags() ([]models.Tag, error) {
	return db.GetAllTags()
}

func (a *App) CreateTag(data models.Tag) (models.Tag, error) {
	return db.CreateTag(data)
}

func (a *App) DeleteTag(id string) (bool, error) {
	return db.DeleteTag(id)
}

func (a *App) GetNoteTags(noteId string) ([]models.Tag, error) {
	return db.GetNoteTags(noteId)
}

func (a *App) AddNoteTag(noteId string, tagId string) (bool, error) {
	return db.AddNoteTag(noteId, tagId)
}

func (a *App) RemoveNoteTag(noteId string, tagId string) (bool, error) {
	return db.RemoveNoteTag(noteId, tagId)
}

// ── Bookmarks ───────────────────────────────────────────────────────────

func (a *App) GetBookmarks(lectureId string) ([]models.Bookmark, error) {
	return db.GetBookmarks(lectureId)
}

func (a *App) CreateBookmark(data models.Bookmark) (models.Bookmark, error) {
	return db.CreateBookmark(data)
}

func (a *App) DeleteBookmark(id string) (bool, error) {
	return db.DeleteBookmark(id)
}

// ── PDF Comments ────────────────────────────────────────────────────────

func (a *App) GetPdfComments(pdfPath string, lectureId string) ([]models.PdfComment, error) {
	return db.GetPdfComments(pdfPath, lectureId)
}

func (a *App) CreatePdfComment(data models.PdfComment) (models.PdfComment, error) {
	return db.CreatePdfComment(data)
}

func (a *App) UpdatePdfComment(id string, data map[string]interface{}) (*models.PdfComment, error) {
	return db.UpdatePdfComment(id, data)
}

func (a *App) DeletePdfComment(id string) (bool, error) {
	return db.DeletePdfComment(id)
}

// ── Chapters ────────────────────────────────────────────────────────────

func (a *App) GetChapters(lectureId string) ([]models.Chapter, error) {
	return db.GetChapters(lectureId)
}

func (a *App) CreateChapter(data models.Chapter) (models.Chapter, error) {
	return db.CreateChapter(data)
}

func (a *App) DeleteChapter(id string) (bool, error) {
	return db.DeleteChapter(id)
}

// ── Study Sessions ──────────────────────────────────────────────────────

func (a *App) LogSession(data models.StudySession) (models.StudySession, error) {
	return db.LogSession(data)
}

func (a *App) GetSessions(lectureId string) ([]models.StudySession, error) {
	return db.GetSessions(lectureId)
}

// ── Settings ────────────────────────────────────────────────────────────

func (a *App) GetSettings() (models.AppSettings, error) {
	return db.GetSettings()
}

func (a *App) UpdateSetting(key string, value interface{}) (models.AppSettings, error) {
	return db.UpdateSetting(key, value)
}

// ── Stats & Search ──────────────────────────────────────────────────────

func (a *App) GetStats() (models.StudyStats, error) {
	return db.GetStats()
}

func (a *App) SearchLibrary(query string) ([]models.LibrarySearchResult, error) {
	return db.SearchLibrary(query)
}

func (a *App) GetDueReviews() ([]models.DueReviewItem, error) {
	return db.GetDueReviews()
}

func (a *App) UpdateReviewSchedule(lectureId string, rating string) (models.ReviewSchedule, error) {
	return db.UpdateReviewScheduleRating(lectureId, rating)
}

func (a *App) GetWeeklyBreakdown() ([]models.DailyStudyBreakdown, error) {
	return db.GetWeeklyBreakdown()
}

func (a *App) GetSeriesPacing() ([]models.SeriesPacingInfo, error) {
	return db.GetSeriesPacing()
}

// ── Quran ───────────────────────────────────────────────────────────────

func (a *App) GetSurahs() ([]models.Surah, error) {
	return quran.GetSurahs()
}

func (a *App) GetAyah(verseKey string) (*models.Ayah, error) {
	return quran.GetAyah(verseKey)
}

func (a *App) SearchQuran(query string, limit int) ([]models.Ayah, error) {
	return quran.SearchQuran(query, limit)
}

// ── File Operations ─────────────────────────────────────────────────────

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func (a *App) ImportAudio(opts models.ImportAudioOptions) (models.Lecture, error) {
	finalPath := opts.FilePath
	if opts.CopyToLibrary {
		userData, err := db.UserDataDir()
		if err != nil {
			return models.Lecture{}, err
		}
		finalPath = filepath.Join(userData, "library", "audio", fmt.Sprintf("%d-%s", time.Now().UnixMilli(), filepath.Base(opts.FilePath)))
		if err := copyFile(opts.FilePath, finalPath); err != nil {
			return models.Lecture{}, err
		}
	}

	title := opts.Title
	if title == "" {
		base := filepath.Base(opts.FilePath)
		ext := filepath.Ext(base)
		title = base[:len(base)-len(ext)]
	}

	created, err := db.CreateLecture(models.Lecture{
		SeriesID:      opts.SeriesID,
		Title:         title,
		OrderIndex:    0,
		AudioPath:     &finalPath,
		PdfPath:       nil,
		IsCopied:      opts.CopyToLibrary,
		Duration:      0,
		LastPosition:  0,
		CompletionPct: 0,
	})
	if err != nil {
		return models.Lecture{}, err
	}

	if opts.SeriesID != nil && *opts.SeriesID != "" {
		if all, err := db.GetLectures(*opts.SeriesID); err == nil {
			_, _ = db.UpdateSeries(*opts.SeriesID, map[string]interface{}{"totalLectures": len(all)})
		}
	}
	return created, nil
}

func (a *App) ImportAudioFile(filePath string, shouldCopy bool) (models.ImportFileResult, error) {
	finalPath := filePath
	if shouldCopy {
		userData, err := db.UserDataDir()
		if err != nil {
			return models.ImportFileResult{}, err
		}
		finalPath = filepath.Join(userData, "library", "audio", fmt.Sprintf("%d-%s", time.Now().UnixMilli(), filepath.Base(filePath)))
		if err := copyFile(filePath, finalPath); err != nil {
			return models.ImportFileResult{}, err
		}
	}
	return models.ImportFileResult{Path: finalPath, Copied: shouldCopy}, nil
}

func (a *App) ImportPdf(opts models.ImportPdfOptions) (models.ImportFileResult, error) {
	finalPath := opts.FilePath
	if opts.CopyToLibrary {
		userData, err := db.UserDataDir()
		if err != nil {
			return models.ImportFileResult{}, err
		}
		finalPath = filepath.Join(userData, "library", "pdf", fmt.Sprintf("%d-%s", time.Now().UnixMilli(), filepath.Base(opts.FilePath)))
		if err := copyFile(opts.FilePath, finalPath); err != nil {
			return models.ImportFileResult{}, err
		}
	}
	if opts.LectureID != nil && *opts.LectureID != "" {
		_, _ = db.UpdateLecture(*opts.LectureID, map[string]interface{}{"pdfPath": finalPath})
	}
	return models.ImportFileResult{Path: finalPath, Copied: opts.CopyToLibrary}, nil
}

func (a *App) GetAudioMetadata(filePath string) *models.AudioMetadata {
	st, err := os.Stat(filePath)
	if err != nil {
		return nil
	}
	return &models.AudioMetadata{
		FileName:      filepath.Base(filePath),
		FileSizeBytes: st.Size(),
		Path:          filePath,
	}
}

func (a *App) OpenDialog(opts models.OpenDialogOptions) ([]string, error) {
	var filters []runtime.FileFilter
	for _, f := range opts.Filters {
		pattern := ""
		for i, ext := range f.Extensions {
			if i > 0 {
				pattern += ";"
			}
			pattern += "*." + ext
		}
		filters = append(filters, runtime.FileFilter{
			DisplayName: f.Name,
			Pattern:     pattern,
		})
	}

	multi := false
	for _, p := range opts.Properties {
		if p == "multiSelections" {
			multi = true
		}
	}

	if multi {
		paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
			Title:   "Select Files",
			Filters: filters,
		})
		if err != nil || paths == nil {
			return []string{}, err
		}
		return paths, nil
	}

	selected, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Select File",
		Filters: filters,
	})
	if err != nil || selected == "" {
		return []string{}, err
	}
	return []string{selected}, nil
}

func (a *App) ReadFileBase64(filePath string) string {
	b, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}

func (a *App) GetMediaBaseURL() string {
	return media.GetBaseURL()
}

func (a *App) GetDataPath() (string, error) {
	return db.UserDataDir()
}

// ── Backup & Restore ────────────────────────────────────────────────────

func (a *App) CreateBackup(opts models.BackupCreateOptions) models.BackupCreateResult {
	if opts.DestinationPath == nil || *opts.DestinationPath == "" {
		chosen, err := a.ChooseBackupSavePath("")
		if err != nil || chosen == "" {
			return models.BackupCreateResult{Success: false, Error: "Backup cancelled by user"}
		}
		opts.DestinationPath = &chosen
	}
	return backup.CreateBackup(opts)
}

func (a *App) InspectBackup(filePath string) models.BackupInspectResult {
	return backup.InspectBackup(filePath)
}

func (a *App) RestoreBackup(opts models.BackupRestoreOptions) models.BackupRestoreResult {
	return backup.RestoreBackup(opts)
}

func (a *App) ChooseBackupSavePath(defaultName string) (string, error) {
	if defaultName == "" {
		defaultName = fmt.Sprintf("ilm-studio-backup-%s.ilm", time.Now().Format("2006-01-02"))
	}
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Save Ilm Studio Backup",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "Ilm Studio Backup (*.ilm)", Pattern: "*.ilm"},
			{DisplayName: "Zip Archive (*.zip)", Pattern: "*.zip"},
		},
	})
}

func (a *App) ChooseBackupOpenPath() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Ilm Studio Backup to Restore",
		Filters: []runtime.FileFilter{
			{DisplayName: "Ilm Studio Backup (*.ilm, *.zip)", Pattern: "*.ilm;*.zip"},
		},
	})
}
