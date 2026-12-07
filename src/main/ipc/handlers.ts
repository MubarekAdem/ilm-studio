import { ipcMain, dialog, app } from 'electron';
import path from 'path';
import fs from 'fs';
import { IPC_CHANNELS } from '../../shared/types';
import type {
  Series,
  Lecture,
  Note,
  Bookmark,
  PdfComment,
  Chapter,
  StudySession,
  AppSettings,
  ImportAudioOptions,
  ImportPdfOptions,
  OpenDialogOptions,
  BackupCreateOptions,
  BackupRestoreOptions,
} from '../../shared/types';
import * as database from '../database';
import * as quranDb from '../database/quran';
import * as backupService from '../backup/backupService';

export function registerIpcHandlers(): void {
  // ── Series ──────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_ALL_SERIES, () => {
    return database.getAllSeries();
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_SERIES, (_event, data: Omit<Series, 'id' | 'createdAt' | 'updatedAt'>) => {
    return database.createSeries(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_UPDATE_SERIES, (_event, id: string, data: Partial<Series>) => {
    return database.updateSeries(id, data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_SERIES, (_event, id: string) => {
    return database.deleteSeries(id);
  });

  // ── Lectures ────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_LECTURES, (_event, seriesId?: string) => {
    return database.getLectures(seriesId);
  });

  ipcMain.handle(IPC_CHANNELS.DB_GET_LECTURE, (_event, id: string) => {
    return database.getLecture(id);
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_LECTURE, (_event, data: Omit<Lecture, 'id' | 'createdAt' | 'updatedAt'>) => {
    return database.createLecture(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_UPDATE_LECTURE, (_event, id: string, data: Partial<Lecture>) => {
    return database.updateLecture(id, data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_LECTURE, (_event, id: string) => {
    return database.deleteLecture(id);
  });

  // ── Notes ───────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_NOTES, (_event, lectureId: string) => {
    return database.getNotes(lectureId);
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_NOTE, (_event, data: Omit<Note, 'id' | 'createdAt' | 'updatedAt'>) => {
    return database.createNote(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_UPDATE_NOTE, (_event, id: string, data: Partial<Note>) => {
    return database.updateNote(id, data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_NOTE, (_event, id: string) => {
    return database.deleteNote(id);
  });

  // ── Tags ────────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_ALL_TAGS, () => {
    return database.getAllTags();
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_TAG, (_event, data: { name: string; category: 'topic' | 'scholar' | 'book' | 'custom' }) => {
    return database.createTag(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_TAG, (_event, id: string) => {
    return database.deleteTag(id);
  });

  ipcMain.handle(IPC_CHANNELS.DB_GET_NOTE_TAGS, (_event, noteId: string) => {
    return database.getNoteTags(noteId);
  });

  ipcMain.handle(IPC_CHANNELS.DB_ADD_NOTE_TAG, (_event, noteId: string, tagId: string) => {
    database.addNoteTag(noteId, tagId);
    return true;
  });

  ipcMain.handle(IPC_CHANNELS.DB_REMOVE_NOTE_TAG, (_event, noteId: string, tagId: string) => {
    database.removeNoteTag(noteId, tagId);
    return true;
  });

  // ── Bookmarks ───────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_BOOKMARKS, (_event, lectureId: string) => {
    return database.getBookmarks(lectureId);
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_BOOKMARK, (_event, data: Omit<Bookmark, 'id' | 'createdAt'>) => {
    return database.createBookmark(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_BOOKMARK, (_event, id: string) => {
    return database.deleteBookmark(id);
  });

  // ── PDF Comments ────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_PDF_COMMENTS, (_event, pdfPath?: string, lectureId?: string) => {
    return database.getPdfComments(pdfPath, lectureId);
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_PDF_COMMENT, (_event, data: Omit<PdfComment, 'id' | 'createdAt' | 'updatedAt'> & { id?: string }) => {
    return database.createPdfComment(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_UPDATE_PDF_COMMENT, (_event, id: string, data: Partial<PdfComment>) => {
    return database.updatePdfComment(id, data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_PDF_COMMENT, (_event, id: string) => {
    return database.deletePdfComment(id);
  });

  // ── Chapters ─────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_CHAPTERS, (_event, lectureId: string) => {
    return database.getChapters(lectureId);
  });

  ipcMain.handle(IPC_CHANNELS.DB_CREATE_CHAPTER, (_event, data: Omit<Chapter, 'id' | 'createdAt'>) => {
    return database.createChapter(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_DELETE_CHAPTER, (_event, id: string) => {
    return database.deleteChapter(id);
  });

  // ── Study Sessions ─────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_LOG_SESSION, (_event, data: Omit<StudySession, 'id'>) => {
    return database.logSession(data);
  });

  ipcMain.handle(IPC_CHANNELS.DB_GET_SESSIONS, (_event, lectureId?: string) => {
    return database.getSessions(lectureId);
  });

  // ── Settings ────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_SETTINGS, () => {
    return database.getSettings();
  });

  ipcMain.handle(IPC_CHANNELS.DB_UPDATE_SETTING, (_event, key: keyof AppSettings, value: string | number | boolean) => {
    database.updateSetting(key, value);
    return database.getSettings();
  });

  // ── Stats ───────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.DB_GET_STATS, () => {
    return database.getStats();
  });

  ipcMain.handle(IPC_CHANNELS.DB_SEARCH_LIBRARY, (_event, query: string) => {
    return database.searchLibrary(query);
  });

  ipcMain.handle(IPC_CHANNELS.DB_GET_DUE_REVIEWS, () => {
    return database.getDueReviews();
  });

  ipcMain.handle(
    IPC_CHANNELS.DB_UPDATE_REVIEW_SCHEDULE,
    (_event, lectureId: string, rating: 'hard' | 'good' | 'easy') => {
      return database.updateReviewScheduleRating(lectureId, rating);
    }
  );

  ipcMain.handle(IPC_CHANNELS.DB_GET_WEEKLY_BREAKDOWN, () => {
    return database.getWeeklyBreakdown();
  });

  ipcMain.handle(IPC_CHANNELS.DB_GET_SERIES_PACING, () => {
    return database.getSeriesPacing();
  });

  // ── Quran ────────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.QURAN_GET_SURAHS, () => {
    return quranDb.getSurahs();
  });

  ipcMain.handle(IPC_CHANNELS.QURAN_GET_AYAH, (_event, verseKey: string) => {
    return quranDb.getAyah(verseKey);
  });

  ipcMain.handle(IPC_CHANNELS.QURAN_SEARCH, (_event, query: string, limit?: number) => {
    return quranDb.searchQuran(query, limit);
  });

  // ── File Operations ─────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.FILE_OPEN_DIALOG, async (_event, options: OpenDialogOptions) => {
    const res = await dialog.showOpenDialog(options as Electron.OpenDialogOptions);
    return res.canceled ? [] : res.filePaths;
  });

  ipcMain.handle(
    IPC_CHANNELS.FILE_IMPORT_AUDIO,
    async (_event, args: ImportAudioOptions | string, shouldCopyArg = false) => {
      let filePath: string;
      let shouldCopy = shouldCopyArg;
      let title = '';
      let seriesId: string | null = null;

      if (typeof args === 'string') {
        filePath = args;
      } else {
        filePath = args.filePath;
        shouldCopy = args.copyToLibrary;
        title = args.title;
        seriesId = args.seriesId;
      }

      let finalAudioPath = filePath;
      if (shouldCopy) {
        const libraryDir = path.join(app.getPath('userData'), 'library', 'audio');
        fs.mkdirSync(libraryDir, { recursive: true });
        finalAudioPath = path.join(libraryDir, `${Date.now()}-${path.basename(filePath)}`);
        fs.copyFileSync(filePath, finalAudioPath);
      }

      // If imported via options, also create the lecture in the database
      if (typeof args !== 'string') {
        const lectureTitle = title || path.basename(filePath, path.extname(filePath));
        const createdLecture = database.createLecture({
          seriesId,
          title: lectureTitle,
          orderIndex: 0,
          audioPath: finalAudioPath,
          pdfPath: null,
          isCopied: shouldCopy,
          duration: 0,
          lastPosition: 0,
          completionPct: 0,
        });

        // If series specified, update total lectures
        if (seriesId) {
          const allInSeries = database.getLectures(seriesId);
          database.updateSeries(seriesId, { totalLectures: allInSeries.length });
        }

        return createdLecture;
      }

      return { path: finalAudioPath, copied: shouldCopy };
    }
  );

  ipcMain.handle(
    IPC_CHANNELS.FILE_IMPORT_PDF,
    async (_event, args: ImportPdfOptions | string, shouldCopyArg = false) => {
      let filePath: string;
      let shouldCopy = shouldCopyArg;
      let lectureId: string | null = null;

      if (typeof args === 'string') {
        filePath = args;
      } else {
        filePath = args.filePath;
        shouldCopy = args.copyToLibrary;
        lectureId = args.lectureId;
      }

      let finalPdfPath = filePath;
      if (shouldCopy) {
        const libraryDir = path.join(app.getPath('userData'), 'library', 'pdf');
        fs.mkdirSync(libraryDir, { recursive: true });
        finalPdfPath = path.join(libraryDir, `${Date.now()}-${path.basename(filePath)}`);
        fs.copyFileSync(filePath, finalPdfPath);
      }

      if (lectureId) {
        database.updateLecture(lectureId, { pdfPath: finalPdfPath });
      }

      return { path: finalPdfPath, copied: shouldCopy };
    }
  );

  ipcMain.handle(IPC_CHANNELS.FILE_GET_AUDIO_METADATA, async (_event, filePath: string) => {
    try {
      const stats = fs.statSync(filePath);
      return {
        fileName: path.basename(filePath),
        fileSizeBytes: stats.size,
        path: filePath,
      };
    } catch {
      return null;
    }
  });

  ipcMain.handle(IPC_CHANNELS.FILE_READ_BUFFER, async (_event, filePath: string) => {
    try {
      return fs.readFileSync(filePath);
    } catch (err) {
      console.error('Failed to read file buffer:', err);
      return null;
    }
  });

  // ── App ─────────────────────────────────────────────────────────────

  ipcMain.handle(IPC_CHANNELS.APP_GET_DATA_PATH, () => {
    return app.getPath('userData');
  });

  // ── Backup & Restore ────────────────────────────────────────────────
  ipcMain.handle(IPC_CHANNELS.BACKUP_CREATE, async (_event, options: BackupCreateOptions) => {
    return backupService.createBackup(options);
  });

  ipcMain.handle(IPC_CHANNELS.BACKUP_INSPECT, async (_event, filePath: string) => {
    return backupService.inspectBackup(filePath);
  });

  ipcMain.handle(IPC_CHANNELS.BACKUP_RESTORE, async (_event, options: BackupRestoreOptions) => {
    return backupService.restoreBackup(options);
  });

  ipcMain.handle(IPC_CHANNELS.BACKUP_CHOOSE_SAVE_PATH, async (_event, defaultName: string) => {
    const res = await dialog.showSaveDialog({
      title: 'Save Ilm Studio Backup',
      defaultPath: defaultName || `ilm-studio-backup-${new Date().toISOString().slice(0, 10)}.ilm`,
      filters: [
        { name: 'Ilm Studio Backup (*.ilm)', extensions: ['ilm'] },
        { name: 'Zip Archive (*.zip)', extensions: ['zip'] },
      ],
    });
    return res.canceled ? null : res.filePath;
  });

  ipcMain.handle(IPC_CHANNELS.BACKUP_CHOOSE_OPEN_PATH, async () => {
    const res = await dialog.showOpenDialog({
      title: 'Select Ilm Studio Backup to Restore',
      properties: ['openFile'],
      filters: [
        { name: 'Ilm Studio Backup (*.ilm, *.zip)', extensions: ['ilm', 'zip'] },
      ],
    });
    return res.canceled || res.filePaths.length === 0 ? null : res.filePaths[0];
  });
}
