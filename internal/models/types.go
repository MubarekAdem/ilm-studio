package models

type Series struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Scholar       string `json:"scholar"`
	Topic         string `json:"topic"`
	Description   string `json:"description"`
	TotalLectures int    `json:"totalLectures"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
}

type Lecture struct {
	ID            string  `json:"id"`
	SeriesID      *string `json:"seriesId"`
	Title         string  `json:"title"`
	OrderIndex    int     `json:"orderIndex"`
	AudioPath     *string `json:"audioPath"`
	PdfPath       *string `json:"pdfPath"`
	IsCopied      bool    `json:"isCopied"`
	Duration      float64 `json:"duration"`
	LastPosition  float64 `json:"lastPosition"`
	CompletionPct float64 `json:"completionPct"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
}

type Note struct {
	ID             string   `json:"id"`
	LectureID      string   `json:"lectureId"`
	Content        string   `json:"content"`
	AudioTimestamp *float64 `json:"audioTimestamp"`
	PdfPage        *int     `json:"pdfPage"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
}

type Tag struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type Bookmark struct {
	ID        string  `json:"id"`
	LectureID string  `json:"lectureId"`
	Type      string  `json:"type"`
	Position  float64 `json:"position"`
	Label     string  `json:"label"`
	Note      string  `json:"note"`
	CreatedAt string  `json:"createdAt"`
}

type PdfComment struct {
	ID          string  `json:"id"`
	PdfPath     string  `json:"pdfPath"`
	LectureID   *string `json:"lectureId"`
	Page        int     `json:"page"`
	XPct        float64 `json:"xPct"`
	YPct        float64 `json:"yPct"`
	Content     string  `json:"content"`
	Color       string  `json:"color"`
	FontStyle   string  `json:"fontStyle"`
	DrawingData *string `json:"drawingData"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

type Chapter struct {
	ID        string  `json:"id"`
	LectureID string  `json:"lectureId"`
	StartTime float64 `json:"startTime"`
	Title     string  `json:"title"`
	CreatedAt string  `json:"createdAt"`
}

type Surah struct {
	ID              int    `json:"id"`
	NameArabic      string `json:"name_arabic"`
	NameSimple      string `json:"name_simple"`
	NameEnglish     string `json:"name_english"`
	RevelationPlace string `json:"revelation_place"`
	VersesCount     int    `json:"verses_count"`
}

type Ayah struct {
	ID                int     `json:"id"`
	SurahID           int     `json:"surah_id"`
	AyahNumber        int     `json:"ayah_number"`
	VerseKey          string  `json:"verse_key"`
	TextUthmani       string  `json:"text_uthmani"`
	TranslationEn     string  `json:"translation_en"`
	SurahNameArabic   *string `json:"surah_name_arabic,omitempty"`
	SurahNameSimple   *string `json:"surah_name_simple,omitempty"`
	SurahNameEnglish  *string `json:"surah_name_english,omitempty"`
}

type LibrarySearchResult struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Snippet   string  `json:"snippet"`
	SeriesID  *string `json:"seriesId,omitempty"`
	LectureID *string `json:"lectureId,omitempty"`
}

type StudySession struct {
	ID        string  `json:"id"`
	LectureID string  `json:"lectureId"`
	StartTime string  `json:"startTime"`
	EndTime   string  `json:"endTime"`
	Duration  float64 `json:"duration"`
}

type ReviewSchedule struct {
	ID             string `json:"id"`
	LectureID      string `json:"lectureId"`
	NextReviewDate string `json:"nextReviewDate"`
	IntervalDays   int    `json:"intervalDays"`
}

type AppSettings struct {
	Theme                 string  `json:"theme"`
	PlaybackSpeed         float64 `json:"playbackSpeed"`
	DailyGoalMinutes      int     `json:"dailyGoalMinutes"`
	DefaultImportMode     string  `json:"defaultImportMode"`
	FontSize              int     `json:"fontSize"`
	ArabicFontSize        int     `json:"arabicFontSize"`
	LaunchReminderEnabled bool    `json:"launchReminderEnabled"`
	ChromeReminderEnabled bool    `json:"chromeReminderEnabled"`
	MinimizeToTrayEnabled bool    `json:"minimizeToTrayEnabled"`
	ReminderIntervalHours int     `json:"reminderIntervalHours"`
}

type DailyStudyBreakdown struct {
	Date     string `json:"date"`
	DayLabel string `json:"dayLabel"`
	Minutes  int    `json:"minutes"`
}

type DueReviewItem struct {
	ID             string `json:"id"`
	LectureID      string `json:"lectureId"`
	LectureTitle   string `json:"lectureTitle"`
	SeriesTitle    string `json:"seriesTitle,omitempty"`
	NextReviewDate string `json:"nextReviewDate"`
	IntervalDays   int    `json:"intervalDays"`
	IsDue          bool   `json:"isDue"`
}

type SeriesPacingNextLecture struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	AudioPath *string `json:"audioPath"`
	PdfPath   *string `json:"pdfPath"`
}

type SeriesPacingInfo struct {
	SeriesID          string                   `json:"seriesId"`
	Title             string                   `json:"title"`
	Scholar           string                   `json:"scholar"`
	Topic             string                   `json:"topic"`
	TotalLectures     int                      `json:"totalLectures"`
	CompletedLectures int                      `json:"completedLectures"`
	CompletionPct     int                      `json:"completionPct"`
	TargetPerWeek     int                      `json:"targetPerWeek"`
	NextLecture       *SeriesPacingNextLecture `json:"nextLecture,omitempty"`
}

type StudyStats struct {
	TotalSeries           int                   `json:"totalSeries"`
	TotalLectures         int                   `json:"totalLectures"`
	CompletedLectures     int                   `json:"completedLectures"`
	TotalStudyTimeMinutes int                   `json:"totalStudyTimeMinutes"`
	CurrentStreak         int                   `json:"currentStreak"`
	LongestStreak         int                   `json:"longestStreak"`
	TodayMinutes          int                   `json:"todayMinutes"`
	WeekMinutes           int                   `json:"weekMinutes"`
	RecentSessions        []StudySession        `json:"recentSessions"`
	WeeklyBreakdown       []DailyStudyBreakdown `json:"weeklyBreakdown,omitempty"`
}

type ImportAudioOptions struct {
	FilePath      string  `json:"filePath"`
	Title         string  `json:"title"`
	SeriesID      *string `json:"seriesId"`
	CopyToLibrary bool    `json:"copyToLibrary"`
}

type ImportPdfOptions struct {
	FilePath      string  `json:"filePath"`
	LectureID     *string `json:"lectureId"`
	CopyToLibrary bool    `json:"copyToLibrary"`
}

type ImportFileResult struct {
	Path   string `json:"path"`
	Copied bool   `json:"copied"`
}

type AudioMetadata struct {
	FileName      string `json:"fileName"`
	FileSizeBytes int64  `json:"fileSizeBytes"`
	Path          string `json:"path"`
}

type OpenDialogFilter struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
}

type OpenDialogOptions struct {
	Filters    []OpenDialogFilter `json:"filters,omitempty"`
	Properties []string           `json:"properties,omitempty"`
}

type BackupCounts struct {
	Series      int `json:"series"`
	Lectures    int `json:"lectures"`
	Notes       int `json:"notes"`
	Tags        int `json:"tags"`
	Bookmarks   int `json:"bookmarks"`
	PdfComments int `json:"pdfComments"`
	Chapters    int `json:"chapters"`
	Sessions    int `json:"sessions"`
}

type BackupManifest struct {
	Version    int          `json:"version"`
	AppName    string       `json:"appName"`
	AppVersion string       `json:"appVersion"`
	CreatedAt  string       `json:"createdAt"`
	HasMedia   bool         `json:"hasMedia"`
	Counts     BackupCounts `json:"counts"`
}

type BackupCreateOptions struct {
	IncludeMedia    bool    `json:"includeMedia"`
	DestinationPath *string `json:"destinationPath,omitempty"`
}

type BackupCreateResult struct {
	Success       bool            `json:"success"`
	FilePath      string          `json:"filePath,omitempty"`
	FileSizeBytes int64           `json:"fileSizeBytes,omitempty"`
	Manifest      *BackupManifest `json:"manifest,omitempty"`
	Error         string          `json:"error,omitempty"`
}

type BackupInspectResult struct {
	Success  bool            `json:"success"`
	FilePath string          `json:"filePath"`
	Manifest *BackupManifest `json:"manifest,omitempty"`
	Error    string          `json:"error,omitempty"`
}

type BackupRestoreOptions struct {
	FilePath string `json:"filePath"`
	Mode     string `json:"mode"` // "merge" | "clean"
}

type BackupRestoredCounts struct {
	Series      int `json:"series"`
	Lectures    int `json:"lectures"`
	Notes       int `json:"notes"`
	PdfComments int `json:"pdfComments"`
}

type BackupRestoreResult struct {
	Success            bool                  `json:"success"`
	SafetySnapshotPath string                `json:"safetySnapshotPath,omitempty"`
	RestoredCounts     *BackupRestoredCounts `json:"restoredCounts,omitempty"`
	Error              string                `json:"error,omitempty"`
}
