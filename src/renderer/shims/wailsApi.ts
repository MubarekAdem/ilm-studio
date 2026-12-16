import type { ElectronAPI } from '../../main/preload';
import type {
  AppSettings,
  BackupCreateOptions,
  BackupRestoreOptions,
  Bookmark,
  Chapter,
  ImportAudioOptions,
  ImportPdfOptions,
  Lecture,
  Note,
  OpenDialogOptions,
  PdfComment,
  Series,
  StudySession,
  Tag,
} from '../../shared/types';
import { toMediaUrl } from '../utils/mediaUrl';

function getApp() {
  const app = window.go?.main?.App;
  if (!app) {
    throw new Error('Wails backend bindings (window.go.main.App) are not available');
  }
  return app;
}

const wailsApi: ElectronAPI = {
  // ── Series ──
  getAllSeries: () => getApp().GetAllSeries(),
  createSeries: (data: Omit<Series, 'id' | 'createdAt' | 'updatedAt'>) =>
    getApp().CreateSeries(data),
  updateSeries: async (id: string, data: Partial<Series>) => {
    const res = await getApp().UpdateSeries(id, data);
    return res ?? undefined;
  },
  deleteSeries: (id: string) => getApp().DeleteSeries(id),

  // ── Lectures ──
  getLectures: (seriesId?: string) => getApp().GetLectures(seriesId ?? ''),
  getLecture: async (id: string) => {
    const res = await getApp().GetLecture(id);
    return res ?? undefined;
  },
  createLecture: (data: Omit<Lecture, 'id' | 'createdAt' | 'updatedAt'>) =>
    getApp().CreateLecture(data),
  updateLecture: async (id: string, data: Partial<Lecture>) => {
    const res = await getApp().UpdateLecture(id, data);
    return res ?? undefined;
  },
  deleteLecture: (id: string) => getApp().DeleteLecture(id),

  // ── Notes ──
  getNotes: (lectureId: string) => getApp().GetNotes(lectureId),
  createNote: (data: Omit<Note, 'id' | 'createdAt' | 'updatedAt'>) =>
    getApp().CreateNote(data),
  updateNote: async (id: string, data: Partial<Note>) => {
    const res = await getApp().UpdateNote(id, data);
    return res ?? undefined;
  },
  deleteNote: (id: string) => getApp().DeleteNote(id),

  // ── Tags ──
  getAllTags: () => getApp().GetAllTags(),
  createTag: (data: Omit<Tag, 'id'>) => getApp().CreateTag(data),
  deleteTag: (id: string) => getApp().DeleteTag(id),
  getNoteTags: (noteId: string) => getApp().GetNoteTags(noteId),
  addNoteTag: (noteId: string, tagId: string) => getApp().AddNoteTag(noteId, tagId),
  removeNoteTag: (noteId: string, tagId: string) => getApp().RemoveNoteTag(noteId, tagId),

  // ── Bookmarks ──
  getBookmarks: (lectureId: string) => getApp().GetBookmarks(lectureId),
  createBookmark: (data: Omit<Bookmark, 'id' | 'createdAt'>) =>
    getApp().CreateBookmark(data),
  deleteBookmark: (id: string) => getApp().DeleteBookmark(id),

  // ── PDF Comments ──
  getPdfComments: (pdfPath?: string, lectureId?: string) =>
    getApp().GetPdfComments(pdfPath ?? '', lectureId ?? ''),
  createPdfComment: (
    data: Omit<PdfComment, 'id' | 'createdAt' | 'updatedAt'> & { id?: string }
  ) => getApp().CreatePdfComment(data),
  updatePdfComment: async (id: string, data: Partial<PdfComment>) => {
    const res = await getApp().UpdatePdfComment(id, data);
    return res ?? undefined;
  },
  deletePdfComment: (id: string) => getApp().DeletePdfComment(id),

  // ── Chapters ──
  getChapters: (lectureId: string) => getApp().GetChapters(lectureId),
  createChapter: (data: Omit<Chapter, 'id' | 'createdAt'>) =>
    getApp().CreateChapter(data),
  deleteChapter: (id: string) => getApp().DeleteChapter(id),

  // ── Study Sessions ──
  logSession: (data: Omit<StudySession, 'id'>) => getApp().LogSession(data),
  getSessions: (lectureId?: string) => getApp().GetSessions(lectureId ?? ''),

  // ── Settings ──
  getSettings: () => getApp().GetSettings(),
  updateSetting: (key: keyof AppSettings, value: string | number | boolean) =>
    getApp().UpdateSetting(String(key), value),

  // ── Stats & Analytics ──
  getStats: () => getApp().GetStats(),
  searchLibrary: (query: string) => getApp().SearchLibrary(query),
  getDueReviews: () => getApp().GetDueReviews(),
  updateReviewSchedule: (lectureId: string, rating: 'hard' | 'good' | 'easy') =>
    getApp().UpdateReviewSchedule(lectureId, rating),
  getWeeklyBreakdown: () => getApp().GetWeeklyBreakdown(),
  getSeriesPacing: () => getApp().GetSeriesPacing(),

  // ── Quran ──
  getSurahs: () => getApp().GetSurahs(),
  getAyah: (verseKey: string) => getApp().GetAyah(verseKey),
  searchQuran: (query: string, limit = 20) => getApp().SearchQuran(query, limit ?? 20),

  // ── File operations ──
  importAudio: (args: ImportAudioOptions | string, shouldCopy = false) => {
    if (typeof args === 'string') {
      return getApp().ImportAudioFile(args, shouldCopy);
    }
    return getApp().ImportAudio(args);
  },
  importPdf: (args: ImportPdfOptions | string, shouldCopy = false) => {
    if (typeof args === 'string') {
      return getApp().ImportPdf({
        filePath: args,
        lectureId: null,
        copyToLibrary: shouldCopy,
      });
    }
    return getApp().ImportPdf(args);
  },
  getAudioMetadata: (filePath: string) => getApp().GetAudioMetadata(filePath),
  openDialog: (options: OpenDialogOptions) =>
    getApp().OpenDialog({
      filters: options?.filters ?? [],
      properties: options?.properties ?? [],
    }),
  openFileDialog: (options: OpenDialogOptions) =>
    getApp().OpenDialog({
      filters: options?.filters ?? [],
      properties: options?.properties ?? [],
    }),
  readFileBuffer: async (filePath: string): Promise<Uint8Array | null> => {
    try {
      const url = toMediaUrl(filePath);
      if (url && (url.startsWith('http://') || url.startsWith('https://'))) {
        const res = await fetch(url);
        if (res.ok) {
          const buf = await res.arrayBuffer();
          return new Uint8Array(buf);
        }
      }
      const b64: string = await getApp().ReadFileBase64(filePath);
      if (!b64) return null;
      const binary = atob(b64);
      const bytes = new Uint8Array(binary.length);
      for (let i = 0; i < binary.length; i++) {
        bytes[i] = binary.charCodeAt(i);
      }
      return bytes;
    } catch (err) {
      console.error('Wails readFileBuffer failed:', err);
      return null;
    }
  },

  // ── App ──
  getDataPath: () => getApp().GetDataPath(),

  // ── Backup & Restore ──
  createBackup: (options: BackupCreateOptions) =>
    getApp().CreateBackup({
      includeMedia: !!options.includeMedia,
      destinationPath: options.destinationPath ?? null,
    }),
  inspectBackup: (filePath: string) => getApp().InspectBackup(filePath),
  restoreBackup: (options: BackupRestoreOptions) => getApp().RestoreBackup(options),
  chooseBackupSavePath: (defaultName?: string) =>
    getApp().ChooseBackupSavePath(defaultName ?? ''),
  chooseBackupOpenPath: () => getApp().ChooseBackupOpenPath(),
};

export async function initWailsBridge(): Promise<void> {
  if (!window.api && window.go?.main?.App) {
    window.api = wailsApi;
    try {
      const mediaUrl = await window.go.main.App.GetMediaBaseURL();
      if (mediaUrl) {
        window.__ILM_MEDIA_BASE_URL__ = mediaUrl;
      }
    } catch (e) {
      console.warn('Could not fetch Wails media base URL:', e);
    }
  }
}
