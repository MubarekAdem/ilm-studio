package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"ilm-studio/internal/models"
	_ "modernc.org/sqlite"
)

var (
	conn *sql.DB
	mu   sync.RWMutex
)

func UserDataDir() (string, error) {
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cfg, "Ilm Studio")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func DbPath() (string, error) {
	dir, err := UserDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ilm-studio.db"), nil
}

func Init() error {
	mu.Lock()
	defer mu.Unlock()
	return initLocked()
}

func initLocked() error {
	dbPath, err := DbPath()
	if err != nil {
		return err
	}
	d, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	d.SetMaxOpenConns(1)
	if _, err := d.Exec(`PRAGMA journal_mode = WAL; PRAGMA foreign_keys = ON; PRAGMA busy_timeout = 5000;`); err != nil {
		d.Close()
		return err
	}
	conn = d
	if err := createTables(); err != nil {
		return err
	}
	return seedDefaults()
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	if conn != nil {
		_ = conn.Close()
		conn = nil
	}
}

func Reopen() error {
	mu.Lock()
	defer mu.Unlock()
	if conn != nil {
		_ = conn.Close()
		conn = nil
	}
	return initLocked()
}

func GetDB() *sql.DB {
	return conn
}

func createTables() error {
	_, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS series (
			id            TEXT PRIMARY KEY,
			title         TEXT NOT NULL,
			scholar       TEXT NOT NULL DEFAULT '',
			topic         TEXT NOT NULL DEFAULT '',
			description   TEXT NOT NULL DEFAULT '',
			totalLectures INTEGER NOT NULL DEFAULT 0,
			createdAt     TEXT NOT NULL DEFAULT (datetime('now')),
			updatedAt     TEXT NOT NULL DEFAULT (datetime('now'))
		);

		CREATE TABLE IF NOT EXISTS lectures (
			id            TEXT PRIMARY KEY,
			seriesId      TEXT,
			title         TEXT NOT NULL,
			orderIndex    INTEGER NOT NULL DEFAULT 0,
			audioPath     TEXT,
			pdfPath       TEXT,
			isCopied      INTEGER NOT NULL DEFAULT 0,
			duration      REAL NOT NULL DEFAULT 0,
			lastPosition  REAL NOT NULL DEFAULT 0,
			completionPct REAL NOT NULL DEFAULT 0,
			createdAt     TEXT NOT NULL DEFAULT (datetime('now')),
			updatedAt     TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (seriesId) REFERENCES series(id) ON DELETE SET NULL
		);

		CREATE TABLE IF NOT EXISTS notes (
			id             TEXT PRIMARY KEY,
			lectureId      TEXT NOT NULL,
			content        TEXT NOT NULL DEFAULT '{}',
			audioTimestamp REAL,
			pdfPage        INTEGER,
			createdAt      TEXT NOT NULL DEFAULT (datetime('now')),
			updatedAt      TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (lectureId) REFERENCES lectures(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS tags (
			id       TEXT PRIMARY KEY,
			name     TEXT NOT NULL,
			category TEXT NOT NULL CHECK (category IN ('topic','scholar','book','custom'))
		);

		CREATE TABLE IF NOT EXISTS note_tags (
			noteId TEXT NOT NULL,
			tagId  TEXT NOT NULL,
			PRIMARY KEY (noteId, tagId),
			FOREIGN KEY (noteId) REFERENCES notes(id) ON DELETE CASCADE,
			FOREIGN KEY (tagId)  REFERENCES tags(id)  ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS bookmarks (
			id        TEXT PRIMARY KEY,
			lectureId TEXT NOT NULL,
			type      TEXT NOT NULL CHECK (type IN ('audio','pdf')),
			position  REAL NOT NULL DEFAULT 0,
			label     TEXT NOT NULL DEFAULT '',
			note      TEXT NOT NULL DEFAULT '',
			createdAt TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (lectureId) REFERENCES lectures(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS chapters (
			id        TEXT PRIMARY KEY,
			lectureId TEXT NOT NULL,
			startTime REAL NOT NULL DEFAULT 0,
			title     TEXT NOT NULL,
			createdAt TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (lectureId) REFERENCES lectures(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS study_sessions (
			id        TEXT PRIMARY KEY,
			lectureId TEXT NOT NULL,
			startTime TEXT NOT NULL,
			endTime   TEXT NOT NULL,
			duration  REAL NOT NULL DEFAULT 0,
			FOREIGN KEY (lectureId) REFERENCES lectures(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS review_schedule (
			id             TEXT PRIMARY KEY,
			lectureId      TEXT NOT NULL,
			nextReviewDate TEXT NOT NULL,
			intervalDays   INTEGER NOT NULL DEFAULT 1,
			FOREIGN KEY (lectureId) REFERENCES lectures(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS pdf_comments (
			id          TEXT PRIMARY KEY,
			pdfPath     TEXT NOT NULL,
			lectureId   TEXT,
			page        INTEGER NOT NULL,
			xPct        REAL NOT NULL DEFAULT 50,
			yPct        REAL NOT NULL DEFAULT 50,
			content     TEXT NOT NULL DEFAULT '',
			color       TEXT NOT NULL DEFAULT 'amber',
			fontStyle   TEXT NOT NULL DEFAULT 'handwriting',
			drawingData TEXT,
			createdAt   TEXT NOT NULL DEFAULT (datetime('now')),
			updatedAt   TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE INDEX IF NOT EXISTS idx_pdf_comments_path ON pdf_comments(pdfPath);
		CREATE INDEX IF NOT EXISTS idx_pdf_comments_lecture ON pdf_comments(lectureId);
	`)
	return err
}

func defaultSettings() models.AppSettings {
	return models.AppSettings{
		Theme:                 "dark",
		PlaybackSpeed:         1,
		DailyGoalMinutes:      30,
		DefaultImportMode:     "ask",
		FontSize:              16,
		ArabicFontSize:        22,
		LaunchReminderEnabled: true,
		ChromeReminderEnabled: true,
		MinimizeToTrayEnabled: true,
		ReminderIntervalHours: 1,
	}
}

func seedDefaults() error {
	defaults := map[string]string{
		"theme":                 "dark",
		"playbackSpeed":         "1",
		"dailyGoalMinutes":      "30",
		"defaultImportMode":     "ask",
		"fontSize":              "16",
		"arabicFontSize":        "22",
		"launchReminderEnabled": "true",
		"chromeReminderEnabled": "true",
		"minimizeToTrayEnabled": "true",
		"reminderIntervalHours": "1",
	}
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO settings (key, value) VALUES (?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for k, v := range defaults {
		if _, err := stmt.Exec(k, v); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func nowISO() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

// ── Series ──────────────────────────────────────────────────────────────

func GetAllSeries() ([]models.Series, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`SELECT id, title, scholar, topic, description, totalLectures, createdAt, updatedAt FROM series ORDER BY updatedAt DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Series, 0)
	for rows.Next() {
		var s models.Series
		if err := rows.Scan(&s.ID, &s.Title, &s.Scholar, &s.Topic, &s.Description, &s.TotalLectures, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func CreateSeries(s models.Series) (models.Series, error) {
	mu.Lock()
	defer mu.Unlock()
	s.ID = uuid.NewString()
	ts := nowISO()
	s.CreatedAt = ts
	s.UpdatedAt = ts
	_, err := conn.Exec(
		`INSERT INTO series (id, title, scholar, topic, description, totalLectures, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.Title, s.Scholar, s.Topic, s.Description, s.TotalLectures, s.CreatedAt, s.UpdatedAt,
	)
	return s, err
}

func UpdateSeries(id string, patch map[string]interface{}) (*models.Series, error) {
	mu.Lock()
	defer mu.Unlock()
	var s models.Series
	err := conn.QueryRow(`SELECT id, title, scholar, topic, description, totalLectures, createdAt, updatedAt FROM series WHERE id = ?`, id).
		Scan(&s.ID, &s.Title, &s.Scholar, &s.Topic, &s.Description, &s.TotalLectures, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	applyPatch(&s, patch)
	s.UpdatedAt = nowISO()
	_, err = conn.Exec(
		`UPDATE series SET title=?, scholar=?, topic=?, description=?, totalLectures=?, updatedAt=? WHERE id=?`,
		s.Title, s.Scholar, s.Topic, s.Description, s.TotalLectures, s.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func DeleteSeries(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM series WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ── Lectures ────────────────────────────────────────────────────────────

func scanLecture(scanner interface {
	Scan(dest ...interface{}) error
}) (models.Lecture, error) {
	var l models.Lecture
	var seriesID, audioPath, pdfPath sql.NullString
	var isCopied int
	err := scanner.Scan(&l.ID, &seriesID, &l.Title, &l.OrderIndex, &audioPath, &pdfPath, &isCopied, &l.Duration, &l.LastPosition, &l.CompletionPct, &l.CreatedAt, &l.UpdatedAt)
	if err != nil {
		return l, err
	}
	if seriesID.Valid {
		v := seriesID.String
		l.SeriesID = &v
	}
	if audioPath.Valid {
		v := audioPath.String
		l.AudioPath = &v
	}
	if pdfPath.Valid {
		v := pdfPath.String
		l.PdfPath = &v
	}
	l.IsCopied = isCopied != 0
	return l, nil
}

func GetLectures(seriesID string) ([]models.Lecture, error) {
	mu.RLock()
	defer mu.RUnlock()
	var rows *sql.Rows
	var err error
	if seriesID != "" {
		rows, err = conn.Query(`SELECT id, seriesId, title, orderIndex, audioPath, pdfPath, isCopied, duration, lastPosition, completionPct, createdAt, updatedAt FROM lectures WHERE seriesId = ? ORDER BY orderIndex`, seriesID)
	} else {
		rows, err = conn.Query(`SELECT id, seriesId, title, orderIndex, audioPath, pdfPath, isCopied, duration, lastPosition, completionPct, createdAt, updatedAt FROM lectures ORDER BY updatedAt DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Lecture, 0)
	for rows.Next() {
		l, err := scanLecture(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

func GetLecture(id string) (*models.Lecture, error) {
	mu.RLock()
	defer mu.RUnlock()
	l, err := scanLecture(conn.QueryRow(`SELECT id, seriesId, title, orderIndex, audioPath, pdfPath, isCopied, duration, lastPosition, completionPct, createdAt, updatedAt FROM lectures WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func CreateLecture(l models.Lecture) (models.Lecture, error) {
	mu.Lock()
	defer mu.Unlock()
	l.ID = uuid.NewString()
	ts := nowISO()
	l.CreatedAt = ts
	l.UpdatedAt = ts
	copied := 0
	if l.IsCopied {
		copied = 1
	}
	_, err := conn.Exec(
		`INSERT INTO lectures (id, seriesId, title, orderIndex, audioPath, pdfPath, isCopied, duration, lastPosition, completionPct, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.ID, nullStr(l.SeriesID), l.Title, l.OrderIndex, nullStr(l.AudioPath), nullStr(l.PdfPath), copied, l.Duration, l.LastPosition, l.CompletionPct, l.CreatedAt, l.UpdatedAt,
	)
	return l, err
}

func UpdateLecture(id string, patch map[string]interface{}) (*models.Lecture, error) {
	mu.Lock()
	defer mu.Unlock()
	l, err := scanLecture(conn.QueryRow(`SELECT id, seriesId, title, orderIndex, audioPath, pdfPath, isCopied, duration, lastPosition, completionPct, createdAt, updatedAt FROM lectures WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	applyPatch(&l, patch)
	l.UpdatedAt = nowISO()
	copied := 0
	if l.IsCopied {
		copied = 1
	}
	_, err = conn.Exec(
		`UPDATE lectures SET seriesId=?, title=?, orderIndex=?, audioPath=?, pdfPath=?, isCopied=?, duration=?, lastPosition=?, completionPct=?, updatedAt=? WHERE id=?`,
		nullStr(l.SeriesID), l.Title, l.OrderIndex, nullStr(l.AudioPath), nullStr(l.PdfPath), copied, l.Duration, l.LastPosition, l.CompletionPct, l.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func DeleteLecture(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM lectures WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ── Notes ───────────────────────────────────────────────────────────────

func scanNote(scanner interface {
	Scan(dest ...interface{}) error
}) (models.Note, error) {
	var n models.Note
	var audioTs sql.NullFloat64
	var pdfPage sql.NullInt64
	err := scanner.Scan(&n.ID, &n.LectureID, &n.Content, &audioTs, &pdfPage, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return n, err
	}
	if audioTs.Valid {
		v := audioTs.Float64
		n.AudioTimestamp = &v
	}
	if pdfPage.Valid {
		v := int(pdfPage.Int64)
		n.PdfPage = &v
	}
	return n, nil
}

func GetNotes(lectureID string) ([]models.Note, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`SELECT id, lectureId, content, audioTimestamp, pdfPage, createdAt, updatedAt FROM notes WHERE lectureId = ? ORDER BY audioTimestamp, createdAt`, lectureID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Note, 0)
	for rows.Next() {
		n, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func CreateNote(n models.Note) (models.Note, error) {
	mu.Lock()
	defer mu.Unlock()
	n.ID = uuid.NewString()
	ts := nowISO()
	n.CreatedAt = ts
	n.UpdatedAt = ts
	_, err := conn.Exec(
		`INSERT INTO notes (id, lectureId, content, audioTimestamp, pdfPage, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		n.ID, n.LectureID, n.Content, nullFloat(n.AudioTimestamp), nullInt(n.PdfPage), n.CreatedAt, n.UpdatedAt,
	)
	return n, err
}

func UpdateNote(id string, patch map[string]interface{}) (*models.Note, error) {
	mu.Lock()
	defer mu.Unlock()
	n, err := scanNote(conn.QueryRow(`SELECT id, lectureId, content, audioTimestamp, pdfPage, createdAt, updatedAt FROM notes WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	applyPatch(&n, patch)
	n.UpdatedAt = nowISO()
	_, err = conn.Exec(
		`UPDATE notes SET content=?, audioTimestamp=?, pdfPage=?, updatedAt=? WHERE id=?`,
		n.Content, nullFloat(n.AudioTimestamp), nullInt(n.PdfPage), n.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func DeleteNote(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM notes WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ── Tags ────────────────────────────────────────────────────────────────

func GetAllTags() ([]models.Tag, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`SELECT id, name, category FROM tags ORDER BY category, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Tag, 0)
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Category); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func CreateTag(t models.Tag) (models.Tag, error) {
	mu.Lock()
	defer mu.Unlock()
	t.ID = uuid.NewString()
	_, err := conn.Exec(`INSERT INTO tags (id, name, category) VALUES (?, ?, ?)`, t.ID, t.Name, t.Category)
	return t, err
}

func DeleteTag(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM tags WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func GetNoteTags(noteID string) ([]models.Tag, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`
		SELECT t.id, t.name, t.category
		FROM tags t
		JOIN note_tags nt ON nt.tagId = t.id
		WHERE nt.noteId = ?
		ORDER BY t.category, t.name
	`, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Tag, 0)
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Category); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func AddNoteTag(noteID, tagID string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	_, err := conn.Exec(`INSERT OR IGNORE INTO note_tags (noteId, tagId) VALUES (?, ?)`, noteID, tagID)
	return err == nil, err
}

func RemoveNoteTag(noteID, tagID string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	_, err := conn.Exec(`DELETE FROM note_tags WHERE noteId = ? AND tagId = ?`, noteID, tagID)
	return err == nil, err
}

// ── Bookmarks ───────────────────────────────────────────────────────────

func GetBookmarks(lectureID string) ([]models.Bookmark, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`SELECT id, lectureId, type, position, label, note, createdAt FROM bookmarks WHERE lectureId = ? ORDER BY position`, lectureID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Bookmark, 0)
	for rows.Next() {
		var b models.Bookmark
		if err := rows.Scan(&b.ID, &b.LectureID, &b.Type, &b.Position, &b.Label, &b.Note, &b.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func CreateBookmark(b models.Bookmark) (models.Bookmark, error) {
	mu.Lock()
	defer mu.Unlock()
	b.ID = uuid.NewString()
	b.CreatedAt = nowISO()
	_, err := conn.Exec(
		`INSERT INTO bookmarks (id, lectureId, type, position, label, note, createdAt) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.LectureID, b.Type, b.Position, b.Label, b.Note, b.CreatedAt,
	)
	return b, err
}

func DeleteBookmark(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM bookmarks WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ── PDF Comments ────────────────────────────────────────────────────────

func scanPdfComment(scanner interface {
	Scan(dest ...interface{}) error
}) (models.PdfComment, error) {
	var c models.PdfComment
	var lectureID, drawingData sql.NullString
	err := scanner.Scan(&c.ID, &c.PdfPath, &lectureID, &c.Page, &c.XPct, &c.YPct, &c.Content, &c.Color, &c.FontStyle, &drawingData, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	if lectureID.Valid {
		v := lectureID.String
		c.LectureID = &v
	}
	if drawingData.Valid {
		v := drawingData.String
		c.DrawingData = &v
	}
	return c, nil
}

func GetPdfComments(pdfPath, lectureID string) ([]models.PdfComment, error) {
	mu.RLock()
	defer mu.RUnlock()
	var rows *sql.Rows
	var err error
	base := `SELECT id, pdfPath, lectureId, page, xPct, yPct, content, color, fontStyle, drawingData, createdAt, updatedAt FROM pdf_comments`
	if pdfPath != "" && lectureID != "" {
		rows, err = conn.Query(base+` WHERE pdfPath = ? OR lectureId = ? ORDER BY page ASC, createdAt ASC`, pdfPath, lectureID)
	} else if pdfPath != "" {
		rows, err = conn.Query(base+` WHERE pdfPath = ? ORDER BY page ASC, createdAt ASC`, pdfPath)
	} else if lectureID != "" {
		rows, err = conn.Query(base+` WHERE lectureId = ? ORDER BY page ASC, createdAt ASC`, lectureID)
	} else {
		rows, err = conn.Query(base + ` ORDER BY page ASC, createdAt ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.PdfComment, 0)
	for rows.Next() {
		c, err := scanPdfComment(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func CreatePdfComment(c models.PdfComment) (models.PdfComment, error) {
	mu.Lock()
	defer mu.Unlock()
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	if c.Color == "" {
		c.Color = "amber"
	}
	if c.FontStyle == "" {
		c.FontStyle = "handwriting"
	}
	ts := nowISO()
	c.CreatedAt = ts
	c.UpdatedAt = ts
	_, err := conn.Exec(
		`INSERT INTO pdf_comments (id, pdfPath, lectureId, page, xPct, yPct, content, color, fontStyle, drawingData, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.PdfPath, nullStr(c.LectureID), c.Page, c.XPct, c.YPct, c.Content, c.Color, c.FontStyle, nullStr(c.DrawingData), c.CreatedAt, c.UpdatedAt,
	)
	return c, err
}

func UpdatePdfComment(id string, patch map[string]interface{}) (*models.PdfComment, error) {
	mu.Lock()
	defer mu.Unlock()
	c, err := scanPdfComment(conn.QueryRow(`SELECT id, pdfPath, lectureId, page, xPct, yPct, content, color, fontStyle, drawingData, createdAt, updatedAt FROM pdf_comments WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	applyPatch(&c, patch)
	c.UpdatedAt = nowISO()
	_, err = conn.Exec(
		`UPDATE pdf_comments SET page = ?, xPct = ?, yPct = ?, content = ?, color = ?, fontStyle = ?, drawingData = ?, updatedAt = ? WHERE id = ?`,
		c.Page, c.XPct, c.YPct, c.Content, c.Color, c.FontStyle, nullStr(c.DrawingData), c.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func DeletePdfComment(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM pdf_comments WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ── Chapters ────────────────────────────────────────────────────────────

func GetChapters(lectureID string) ([]models.Chapter, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`SELECT id, lectureId, startTime, title, createdAt FROM chapters WHERE lectureId = ? ORDER BY startTime`, lectureID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Chapter, 0)
	for rows.Next() {
		var c models.Chapter
		if err := rows.Scan(&c.ID, &c.LectureID, &c.StartTime, &c.Title, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func CreateChapter(c models.Chapter) (models.Chapter, error) {
	mu.Lock()
	defer mu.Unlock()
	c.ID = uuid.NewString()
	c.CreatedAt = nowISO()
	_, err := conn.Exec(`INSERT INTO chapters (id, lectureId, startTime, title, createdAt) VALUES (?, ?, ?, ?, ?)`, c.ID, c.LectureID, c.StartTime, c.Title, c.CreatedAt)
	return c, err
}

func DeleteChapter(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()
	res, err := conn.Exec(`DELETE FROM chapters WHERE id = ?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// ── Study Sessions ──────────────────────────────────────────────────────

func LogSession(s models.StudySession) (models.StudySession, error) {
	mu.Lock()
	defer mu.Unlock()
	s.ID = uuid.NewString()
	_, err := conn.Exec(`INSERT INTO study_sessions (id, lectureId, startTime, endTime, duration) VALUES (?, ?, ?, ?, ?)`, s.ID, s.LectureID, s.StartTime, s.EndTime, s.Duration)
	return s, err
}

func GetSessions(lectureID string) ([]models.StudySession, error) {
	mu.RLock()
	defer mu.RUnlock()
	var rows *sql.Rows
	var err error
	if lectureID != "" {
		rows, err = conn.Query(`SELECT id, lectureId, startTime, endTime, duration FROM study_sessions WHERE lectureId = ? ORDER BY startTime DESC`, lectureID)
	} else {
		rows, err = conn.Query(`SELECT id, lectureId, startTime, endTime, duration FROM study_sessions ORDER BY startTime DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.StudySession, 0)
	for rows.Next() {
		var s models.StudySession
		if err := rows.Scan(&s.ID, &s.LectureID, &s.StartTime, &s.EndTime, &s.Duration); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// ── Review Schedule ─────────────────────────────────────────────────────

func getReviewScheduleLocked(lectureID string) (*models.ReviewSchedule, error) {
	var r models.ReviewSchedule
	err := conn.QueryRow(`SELECT id, lectureId, nextReviewDate, intervalDays FROM review_schedule WHERE lectureId = ?`, lectureID).
		Scan(&r.ID, &r.LectureID, &r.NextReviewDate, &r.IntervalDays)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func GetDueReviews() ([]models.DueReviewItem, error) {
	mu.RLock()
	defer mu.RUnlock()
	today := time.Now().UTC().Format("2006-01-02")
	rows, err := conn.Query(`
		SELECT r.id, r.lectureId, r.nextReviewDate, r.intervalDays,
		       l.title as lectureTitle,
		       COALESCE(s.title, 'General Study') as seriesTitle
		FROM review_schedule r
		JOIN lectures l ON l.id = r.lectureId
		LEFT JOIN series s ON s.id = l.seriesId
		ORDER BY r.nextReviewDate ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.DueReviewItem, 0)
	for rows.Next() {
		var item models.DueReviewItem
		if err := rows.Scan(&item.ID, &item.LectureID, &item.NextReviewDate, &item.IntervalDays, &item.LectureTitle, &item.SeriesTitle); err != nil {
			return nil, err
		}
		item.IsDue = item.NextReviewDate <= today
		list = append(list, item)
	}
	return list, rows.Err()
}

func UpdateReviewScheduleRating(lectureID, rating string) (models.ReviewSchedule, error) {
	mu.Lock()
	defer mu.Unlock()
	existing, err := getReviewScheduleLocked(lectureID)
	if err != nil {
		return models.ReviewSchedule{}, err
	}
	nextInterval := 1
	if existing != nil {
		switch rating {
		case "hard":
			nextInterval = 1
		case "good":
			nextInterval = int(math.Max(3, float64(existing.IntervalDays*2)))
		default:
			nextInterval = int(math.Max(7, float64(existing.IntervalDays*3)))
		}
	} else {
		switch rating {
		case "hard":
			nextInterval = 1
		case "good":
			nextInterval = 3
		default:
			nextInterval = 7
		}
	}
	nextDate := time.Now().AddDate(0, 0, nextInterval).UTC().Format("2006-01-02")
	if existing != nil {
		_, err = conn.Exec(`UPDATE review_schedule SET nextReviewDate=?, intervalDays=? WHERE id=?`, nextDate, nextInterval, existing.ID)
		if err != nil {
			return models.ReviewSchedule{}, err
		}
		existing.NextReviewDate = nextDate
		existing.IntervalDays = nextInterval
		return *existing, nil
	}
	r := models.ReviewSchedule{
		ID:             uuid.NewString(),
		LectureID:      lectureID,
		NextReviewDate: nextDate,
		IntervalDays:   nextInterval,
	}
	_, err = conn.Exec(`INSERT INTO review_schedule (id, lectureId, nextReviewDate, intervalDays) VALUES (?, ?, ?, ?)`, r.ID, r.LectureID, r.NextReviewDate, r.IntervalDays)
	return r, err
}

// ── Settings ────────────────────────────────────────────────────────────

func GetSettings() (models.AppSettings, error) {
	mu.RLock()
	defer mu.RUnlock()
	return getSettingsLocked()
}

func getSettingsLocked() (models.AppSettings, error) {
	s := defaultSettings()
	rows, err := conn.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return s, err
		}
		switch k {
		case "theme":
			s.Theme = v
		case "playbackSpeed":
			_, _ = fmt.Sscanf(v, "%f", &s.PlaybackSpeed)
		case "dailyGoalMinutes":
			_, _ = fmt.Sscanf(v, "%d", &s.DailyGoalMinutes)
		case "defaultImportMode":
			s.DefaultImportMode = v
		case "fontSize":
			_, _ = fmt.Sscanf(v, "%d", &s.FontSize)
		case "arabicFontSize":
			_, _ = fmt.Sscanf(v, "%d", &s.ArabicFontSize)
		case "launchReminderEnabled":
			s.LaunchReminderEnabled = v == "true" || v == "1"
		case "chromeReminderEnabled":
			s.ChromeReminderEnabled = v == "true" || v == "1"
		case "minimizeToTrayEnabled":
			s.MinimizeToTrayEnabled = v == "true" || v == "1"
		case "reminderIntervalHours":
			_, _ = fmt.Sscanf(v, "%d", &s.ReminderIntervalHours)
		}
	}
	return s, rows.Err()
}

func UpdateSetting(key string, value interface{}) (models.AppSettings, error) {
	mu.Lock()
	defer mu.Unlock()
	_, err := conn.Exec(`INSERT OR REPLACE INTO settings (key, value) VALUES (?, ?)`, key, fmt.Sprintf("%v", value))
	if err != nil {
		return models.AppSettings{}, err
	}
	return getSettingsLocked()
}

// ── Stats & Analytics ───────────────────────────────────────────────────

func GetWeeklyBreakdown() ([]models.DailyStudyBreakdown, error) {
	mu.RLock()
	defer mu.RUnlock()
	return getWeeklyBreakdownLocked()
}

func getWeeklyBreakdownLocked() ([]models.DailyStudyBreakdown, error) {
	dayNames := []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	days := make([]models.DailyStudyBreakdown, 0, 7)
	now := time.Now().UTC()
	for i := 6; i >= 0; i-- {
		d := now.AddDate(0, 0, -i)
		dateStr := d.Format("2006-01-02")
		dayLabel := dayNames[int(d.Weekday())]
		var sec float64
		_ = conn.QueryRow(`SELECT COALESCE(SUM(duration), 0) FROM study_sessions WHERE date(startTime) = ?`, dateStr).Scan(&sec)
		days = append(days, models.DailyStudyBreakdown{
			Date:     dateStr,
			DayLabel: dayLabel,
			Minutes:  int(math.Round(sec / 60.0)),
		})
	}
	return days, nil
}

func GetStats() (models.StudyStats, error) {
	mu.RLock()
	defer mu.RUnlock()
	var stats models.StudyStats
	_ = conn.QueryRow(`SELECT COUNT(*) FROM series`).Scan(&stats.TotalSeries)
	_ = conn.QueryRow(`SELECT COUNT(*) FROM lectures`).Scan(&stats.TotalLectures)
	_ = conn.QueryRow(`SELECT COUNT(*) FROM lectures WHERE completionPct >= 100`).Scan(&stats.CompletedLectures)

	var totalStudySec, todaySec, weekSec float64
	_ = conn.QueryRow(`SELECT COALESCE(SUM(duration), 0) FROM study_sessions`).Scan(&totalStudySec)
	todayStr := time.Now().UTC().Format("2006-01-02")
	_ = conn.QueryRow(`SELECT COALESCE(SUM(duration), 0) FROM study_sessions WHERE date(startTime) = ?`, todayStr).Scan(&todaySec)
	_ = conn.QueryRow(`SELECT COALESCE(SUM(duration), 0) FROM study_sessions WHERE date(startTime) >= date('now', '-7 days')`).Scan(&weekSec)

	rows, err := conn.Query(`SELECT DISTINCT date(startTime) as d FROM study_sessions ORDER BY d DESC`)
	var studyDays []string
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var d sql.NullString
			if err := rows.Scan(&d); err == nil && d.Valid && d.String != "" {
				studyDays = append(studyDays, d.String)
			}
		}
	}

	currentStreak := 0
	longestStreak := 0
	if len(studyDays) > 0 {
		today := time.Now().UTC().Truncate(24 * time.Hour)
		checkDate := today
		for _, ds := range studyDays {
			parsed, err := time.Parse("2006-01-02", ds)
			if err != nil {
				continue
			}
			diff := int(math.Round(checkDate.Sub(parsed).Hours() / 24.0))
			if diff <= 1 {
				currentStreak++
				checkDate = parsed
			} else {
				break
			}
		}
		streak := 1
		for i := 1; i < len(studyDays); i++ {
			prev, e1 := time.Parse("2006-01-02", studyDays[i-1])
			curr, e2 := time.Parse("2006-01-02", studyDays[i])
			if e1 == nil && e2 == nil {
				diff := int(math.Round(prev.Sub(curr).Hours() / 24.0))
				if diff == 1 {
					streak++
				} else {
					if streak > longestStreak {
						longestStreak = streak
					}
					streak = 1
				}
			}
		}
		if streak > longestStreak {
			longestStreak = streak
		}
		if currentStreak > longestStreak {
			longestStreak = currentStreak
		}
	}

	recent := make([]models.StudySession, 0)
	sRows, err := conn.Query(`SELECT id, lectureId, startTime, endTime, duration FROM study_sessions ORDER BY startTime DESC LIMIT 10`)
	if err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var ss models.StudySession
			if err := sRows.Scan(&ss.ID, &ss.LectureID, &ss.StartTime, &ss.EndTime, &ss.Duration); err == nil {
				recent = append(recent, ss)
			}
		}
	}

	weekly, _ := getWeeklyBreakdownLocked()
	stats.TotalStudyTimeMinutes = int(math.Round(totalStudySec / 60.0))
	stats.CurrentStreak = currentStreak
	stats.LongestStreak = longestStreak
	stats.TodayMinutes = int(math.Round(todaySec / 60.0))
	stats.WeekMinutes = int(math.Round(weekSec / 60.0))
	stats.RecentSessions = recent
	stats.WeeklyBreakdown = weekly
	return stats, nil
}

var cleanJsonRe = regexp.MustCompile(`[{}"\\[\]]`)
var multiSpaceRe = regexp.MustCompile(`\s+`)

func SearchLibrary(query string) ([]models.LibrarySearchResult, error) {
	mu.RLock()
	defer mu.RUnlock()
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return []models.LibrarySearchResult{}, nil
	}
	q := "%" + trimmed + "%"
	results := make([]models.LibrarySearchResult, 0)

	sRows, err := conn.Query(`SELECT id, title, scholar, topic FROM series WHERE title LIKE ? OR scholar LIKE ? OR topic LIKE ? LIMIT 10`, q, q, q)
	if err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var id, title, scholar, topic string
			if err := sRows.Scan(&id, &title, &scholar, &topic); err == nil {
				if scholar == "" {
					scholar = "Unknown"
				}
				if topic == "" {
					topic = "General"
				}
				sid := id
				results = append(results, models.LibrarySearchResult{
					Type:     "series",
					ID:       id,
					Title:    title,
					Snippet:  fmt.Sprintf("Course by %s • %s", scholar, topic),
					SeriesID: &sid,
				})
			}
		}
	}

	lRows, err := conn.Query(`SELECT id, seriesId, title FROM lectures WHERE title LIKE ? LIMIT 15`, q)
	if err == nil {
		defer lRows.Close()
		for lRows.Next() {
			var id, title string
			var seriesID sql.NullString
			if err := lRows.Scan(&id, &seriesID, &title); err == nil {
				lid := id
				var sid *string
				if seriesID.Valid {
					v := seriesID.String
					sid = &v
				}
				results = append(results, models.LibrarySearchResult{
					Type:      "lecture",
					ID:        id,
					Title:     title,
					Snippet:   "Lecture audio / study session",
					LectureID: &lid,
					SeriesID:  sid,
				})
			}
		}
	}

	nRows, err := conn.Query(`
		SELECT n.id, n.lectureId, n.content, l.title as lectureTitle, l.seriesId
		FROM notes n
		JOIN lectures l ON l.id = n.lectureId
		WHERE n.content LIKE ?
		LIMIT 15
	`, q)
	if err == nil {
		defer nRows.Close()
		for nRows.Next() {
			var id, lectureID, content, lectureTitle string
			var seriesID sql.NullString
			if err := nRows.Scan(&id, &lectureID, &content, &lectureTitle, &seriesID); err == nil {
				clean := cleanJsonRe.ReplaceAllString(content, " ")
				clean = strings.TrimSpace(multiSpaceRe.ReplaceAllString(clean, " "))
				if len(clean) > 120 {
					clean = clean[:120] + "..."
				}
				lid := lectureID
				var sid *string
				if seriesID.Valid {
					v := seriesID.String
					sid = &v
				}
				results = append(results, models.LibrarySearchResult{
					Type:      "note",
					ID:        id,
					Title:     fmt.Sprintf(`Note in "%s"`, lectureTitle),
					Snippet:   clean,
					LectureID: &lid,
					SeriesID:  sid,
				})
			}
		}
	}

	return results, nil
}

func GetSeriesPacing() ([]models.SeriesPacingInfo, error) {
	mu.RLock()
	defer mu.RUnlock()
	rows, err := conn.Query(`SELECT id, title, scholar, topic FROM series ORDER BY title ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type serRow struct{ id, title, scholar, topic string }
	var seriesList []serRow
	for rows.Next() {
		var r serRow
		if err := rows.Scan(&r.id, &r.title, &r.scholar, &r.topic); err == nil {
			seriesList = append(seriesList, r)
		}
	}

	result := make([]models.SeriesPacingInfo, 0, len(seriesList))
	for _, s := range seriesList {
		lRows, err := conn.Query(`SELECT id, title, audioPath, pdfPath, completionPct FROM lectures WHERE seriesId = ? ORDER BY orderIndex ASC, title ASC`, s.id)
		if err != nil {
			continue
		}
		total := 0
		completed := 0
		var next *models.SeriesPacingNextLecture
		for lRows.Next() {
			var id, title string
			var audioPath, pdfPath sql.NullString
			var pct float64
			if err := lRows.Scan(&id, &title, &audioPath, &pdfPath, &pct); err != nil {
				continue
			}
			total++
			if pct >= 90 {
				completed++
			} else if next == nil {
				var ap, pp *string
				if audioPath.Valid {
					v := audioPath.String
					ap = &v
				}
				if pdfPath.Valid {
					v := pdfPath.String
					pp = &v
				}
				next = &models.SeriesPacingNextLecture{
					ID:        id,
					Title:     title,
					AudioPath: ap,
					PdfPath:   pp,
				}
			}
		}
		lRows.Close()

		pct := 0
		if total > 0 {
			pct = int(math.Round(float64(completed) / float64(total) * 100.0))
		}
		scholar := s.scholar
		if scholar == "" {
			scholar = "Unknown Scholar"
		}
		topic := s.topic
		if topic == "" {
			topic = "General Studies"
		}
		result = append(result, models.SeriesPacingInfo{
			SeriesID:          s.id,
			Title:             s.title,
			Scholar:           scholar,
			Topic:             topic,
			TotalLectures:     total,
			CompletedLectures: completed,
			CompletionPct:     pct,
			TargetPerWeek:     2,
			NextLecture:       next,
		})
	}
	return result, nil
}

// ── Helpers ─────────────────────────────────────────────────────────────

func applyPatch(target interface{}, patch map[string]interface{}) {
	if len(patch) == 0 {
		return
	}
	b, err := json.Marshal(patch)
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, target)
}

func nullStr(s *string) interface{} {
	if s == nil {
		return nil
	}
	return *s
}

func nullFloat(f *float64) interface{} {
	if f == nil {
		return nil
	}
	return *f
}

func nullInt(i *int) interface{} {
	if i == nil {
		return nil
	}
	return *i
}
