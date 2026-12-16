package quran

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"ilm-studio/internal/db"
	"ilm-studio/internal/models"
	_ "modernc.org/sqlite"
)

var qdb *sql.DB
var verseKeyRe = regexp.MustCompile(`^\d{1,3}:\d{1,3}$`)

func Init(embeddedQuranDB []byte) error {
	dbPath := resolveQuranDBPath(embeddedQuranDB)
	if dbPath == "" {
		return fmt.Errorf("quran.db not found")
	}
	d, err := sql.Open("sqlite", dbPath+"?mode=ro")
	if err != nil {
		// Fallback without query params if path has special characters
		d, err = sql.Open("sqlite", dbPath)
		if err != nil {
			return err
		}
	}
	d.SetMaxOpenConns(1)
	qdb = d
	return nil
}

func resolveQuranDBPath(embedded []byte) string {
	// Check local assets first
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	candidates := []string{
		filepath.Join("assets", "quran.db"),
		filepath.Join(exeDir, "quran.db"),
		filepath.Join(exeDir, "assets", "quran.db"),
	}
	for _, c := range candidates {
		if c != "" {
			if st, err := os.Stat(c); err == nil && st.Size() > 0 {
				return c
			}
		}
	}

	// Materialize embedded quran.db into userDataDir/cache
	if len(embedded) > 0 {
		if dir, err := db.UserDataDir(); err == nil {
			target := filepath.Join(dir, "quran.db")
			if st, err := os.Stat(target); err != nil || st.Size() != int64(len(embedded)) {
				_ = os.WriteFile(target, embedded, 0644)
			}
			return target
		}
	}
	return ""
}

func Close() {
	if qdb != nil {
		_ = qdb.Close()
		qdb = nil
	}
}

func GetSurahs() ([]models.Surah, error) {
	if qdb == nil {
		return []models.Surah{}, nil
	}
	rows, err := qdb.Query(`SELECT id, name_arabic, name_simple, name_english, revelation_place, verses_count FROM surahs ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Surah, 0)
	for rows.Next() {
		var s models.Surah
		if err := rows.Scan(&s.ID, &s.NameArabic, &s.NameSimple, &s.NameEnglish, &s.RevelationPlace, &s.VersesCount); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func scanAyah(scanner interface {
	Scan(dest ...interface{}) error
}) (models.Ayah, error) {
	var a models.Ayah
	var sAr, sSim, sEn sql.NullString
	err := scanner.Scan(&a.ID, &a.SurahID, &a.AyahNumber, &a.VerseKey, &a.TextUthmani, &a.TranslationEn, &sAr, &sSim, &sEn)
	if err != nil {
		return a, err
	}
	if sAr.Valid {
		v := sAr.String
		a.SurahNameArabic = &v
	}
	if sSim.Valid {
		v := sSim.String
		a.SurahNameSimple = &v
	}
	if sEn.Valid {
		v := sEn.String
		a.SurahNameEnglish = &v
	}
	return a, nil
}

func GetAyah(verseKey string) (*models.Ayah, error) {
	if qdb == nil {
		return nil, nil
	}
	a, err := scanAyah(qdb.QueryRow(`
		SELECT a.id, a.surah_id, a.ayah_number, a.verse_key, a.text_uthmani, a.translation_en,
		       s.name_arabic, s.name_simple, s.name_english
		FROM ayahs a
		JOIN surahs s ON s.id = a.surah_id
		WHERE a.verse_key = ?
	`, strings.TrimSpace(verseKey)))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func SearchQuran(query string, limit int) ([]models.Ayah, error) {
	if qdb == nil {
		return []models.Ayah{}, nil
	}
	q := strings.TrimSpace(query)
	if q == "" {
		return []models.Ayah{}, nil
	}
	if limit <= 0 {
		limit = 20
	}

	if verseKeyRe.MatchString(q) {
		a, err := GetAyah(q)
		if err != nil {
			return nil, err
		}
		if a == nil {
			return []models.Ayah{}, nil
		}
		return []models.Ayah{*a}, nil
	}

	if surahNum, err := strconv.Atoi(q); err == nil && surahNum >= 1 && surahNum <= 114 && strconv.Itoa(surahNum) == q {
		rows, err := qdb.Query(`
			SELECT a.id, a.surah_id, a.ayah_number, a.verse_key, a.text_uthmani, a.translation_en,
			       s.name_arabic, s.name_simple, s.name_english
			FROM ayahs a
			JOIN surahs s ON s.id = a.surah_id
			WHERE a.surah_id = ?
			ORDER BY a.ayah_number ASC
			LIMIT ?
		`, surahNum, limit)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		list := make([]models.Ayah, 0)
		for rows.Next() {
			a, err := scanAyah(rows)
			if err == nil {
				list = append(list, a)
			}
		}
		return list, rows.Err()
	}

	pattern := "%" + q + "%"
	rows, err := qdb.Query(`
		SELECT a.id, a.surah_id, a.ayah_number, a.verse_key, a.text_uthmani, a.translation_en,
		       s.name_arabic, s.name_simple, s.name_english
		FROM ayahs a
		JOIN surahs s ON s.id = a.surah_id
		WHERE a.translation_en LIKE ? OR a.text_uthmani LIKE ? OR s.name_simple LIKE ?
		ORDER BY a.surah_id ASC, a.ayah_number ASC
		LIMIT ?
	`, pattern, pattern, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]models.Ayah, 0)
	for rows.Next() {
		a, err := scanAyah(rows)
		if err == nil {
			list = append(list, a)
		}
	}
	return list, rows.Err()
}
