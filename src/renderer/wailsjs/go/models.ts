export namespace models {
	
	export class AppSettings {
	    theme: string;
	    playbackSpeed: number;
	    dailyGoalMinutes: number;
	    defaultImportMode: string;
	    fontSize: number;
	    arabicFontSize: number;
	    launchReminderEnabled: boolean;
	    chromeReminderEnabled: boolean;
	    minimizeToTrayEnabled: boolean;
	    reminderIntervalHours: number;
	
	    static createFrom(source: any = {}) {
	        return new AppSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.playbackSpeed = source["playbackSpeed"];
	        this.dailyGoalMinutes = source["dailyGoalMinutes"];
	        this.defaultImportMode = source["defaultImportMode"];
	        this.fontSize = source["fontSize"];
	        this.arabicFontSize = source["arabicFontSize"];
	        this.launchReminderEnabled = source["launchReminderEnabled"];
	        this.chromeReminderEnabled = source["chromeReminderEnabled"];
	        this.minimizeToTrayEnabled = source["minimizeToTrayEnabled"];
	        this.reminderIntervalHours = source["reminderIntervalHours"];
	    }
	}
	export class AudioMetadata {
	    fileName: string;
	    fileSizeBytes: number;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioMetadata(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.fileSizeBytes = source["fileSizeBytes"];
	        this.path = source["path"];
	    }
	}
	export class Ayah {
	    id: number;
	    surah_id: number;
	    ayah_number: number;
	    verse_key: string;
	    text_uthmani: string;
	    translation_en: string;
	    surah_name_arabic?: string;
	    surah_name_simple?: string;
	    surah_name_english?: string;
	
	    static createFrom(source: any = {}) {
	        return new Ayah(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.surah_id = source["surah_id"];
	        this.ayah_number = source["ayah_number"];
	        this.verse_key = source["verse_key"];
	        this.text_uthmani = source["text_uthmani"];
	        this.translation_en = source["translation_en"];
	        this.surah_name_arabic = source["surah_name_arabic"];
	        this.surah_name_simple = source["surah_name_simple"];
	        this.surah_name_english = source["surah_name_english"];
	    }
	}
	export class BackupCounts {
	    series: number;
	    lectures: number;
	    notes: number;
	    tags: number;
	    bookmarks: number;
	    pdfComments: number;
	    chapters: number;
	    sessions: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupCounts(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.series = source["series"];
	        this.lectures = source["lectures"];
	        this.notes = source["notes"];
	        this.tags = source["tags"];
	        this.bookmarks = source["bookmarks"];
	        this.pdfComments = source["pdfComments"];
	        this.chapters = source["chapters"];
	        this.sessions = source["sessions"];
	    }
	}
	export class BackupCreateOptions {
	    includeMedia: boolean;
	    destinationPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupCreateOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.includeMedia = source["includeMedia"];
	        this.destinationPath = source["destinationPath"];
	    }
	}
	export class BackupManifest {
	    version: number;
	    appName: string;
	    appVersion: string;
	    createdAt: string;
	    hasMedia: boolean;
	    counts: BackupCounts;
	
	    static createFrom(source: any = {}) {
	        return new BackupManifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.appName = source["appName"];
	        this.appVersion = source["appVersion"];
	        this.createdAt = source["createdAt"];
	        this.hasMedia = source["hasMedia"];
	        this.counts = this.convertValues(source["counts"], BackupCounts);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BackupCreateResult {
	    success: boolean;
	    filePath?: string;
	    fileSizeBytes?: number;
	    manifest?: BackupManifest;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupCreateResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.filePath = source["filePath"];
	        this.fileSizeBytes = source["fileSizeBytes"];
	        this.manifest = this.convertValues(source["manifest"], BackupManifest);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BackupInspectResult {
	    success: boolean;
	    filePath: string;
	    manifest?: BackupManifest;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupInspectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.filePath = source["filePath"];
	        this.manifest = this.convertValues(source["manifest"], BackupManifest);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class BackupRestoreOptions {
	    filePath: string;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupRestoreOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filePath = source["filePath"];
	        this.mode = source["mode"];
	    }
	}
	export class BackupRestoredCounts {
	    series: number;
	    lectures: number;
	    notes: number;
	    pdfComments: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupRestoredCounts(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.series = source["series"];
	        this.lectures = source["lectures"];
	        this.notes = source["notes"];
	        this.pdfComments = source["pdfComments"];
	    }
	}
	export class BackupRestoreResult {
	    success: boolean;
	    safetySnapshotPath?: string;
	    restoredCounts?: BackupRestoredCounts;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new BackupRestoreResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.safetySnapshotPath = source["safetySnapshotPath"];
	        this.restoredCounts = this.convertValues(source["restoredCounts"], BackupRestoredCounts);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Bookmark {
	    id: string;
	    lectureId: string;
	    type: string;
	    position: number;
	    label: string;
	    note: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Bookmark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lectureId = source["lectureId"];
	        this.type = source["type"];
	        this.position = source["position"];
	        this.label = source["label"];
	        this.note = source["note"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Chapter {
	    id: string;
	    lectureId: string;
	    startTime: number;
	    title: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Chapter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lectureId = source["lectureId"];
	        this.startTime = source["startTime"];
	        this.title = source["title"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class DailyStudyBreakdown {
	    date: string;
	    dayLabel: string;
	    minutes: number;
	
	    static createFrom(source: any = {}) {
	        return new DailyStudyBreakdown(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.dayLabel = source["dayLabel"];
	        this.minutes = source["minutes"];
	    }
	}
	export class DueReviewItem {
	    id: string;
	    lectureId: string;
	    lectureTitle: string;
	    seriesTitle?: string;
	    nextReviewDate: string;
	    intervalDays: number;
	    isDue: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DueReviewItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lectureId = source["lectureId"];
	        this.lectureTitle = source["lectureTitle"];
	        this.seriesTitle = source["seriesTitle"];
	        this.nextReviewDate = source["nextReviewDate"];
	        this.intervalDays = source["intervalDays"];
	        this.isDue = source["isDue"];
	    }
	}
	export class ImportAudioOptions {
	    filePath: string;
	    title: string;
	    seriesId?: string;
	    copyToLibrary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportAudioOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filePath = source["filePath"];
	        this.title = source["title"];
	        this.seriesId = source["seriesId"];
	        this.copyToLibrary = source["copyToLibrary"];
	    }
	}
	export class ImportFileResult {
	    path: string;
	    copied: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportFileResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.copied = source["copied"];
	    }
	}
	export class ImportPdfOptions {
	    filePath: string;
	    lectureId?: string;
	    copyToLibrary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportPdfOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filePath = source["filePath"];
	        this.lectureId = source["lectureId"];
	        this.copyToLibrary = source["copyToLibrary"];
	    }
	}
	export class Lecture {
	    id: string;
	    seriesId?: string;
	    title: string;
	    orderIndex: number;
	    audioPath?: string;
	    pdfPath?: string;
	    isCopied: boolean;
	    duration: number;
	    lastPosition: number;
	    completionPct: number;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Lecture(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.seriesId = source["seriesId"];
	        this.title = source["title"];
	        this.orderIndex = source["orderIndex"];
	        this.audioPath = source["audioPath"];
	        this.pdfPath = source["pdfPath"];
	        this.isCopied = source["isCopied"];
	        this.duration = source["duration"];
	        this.lastPosition = source["lastPosition"];
	        this.completionPct = source["completionPct"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class LibrarySearchResult {
	    type: string;
	    id: string;
	    title: string;
	    snippet: string;
	    seriesId?: string;
	    lectureId?: string;
	
	    static createFrom(source: any = {}) {
	        return new LibrarySearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.id = source["id"];
	        this.title = source["title"];
	        this.snippet = source["snippet"];
	        this.seriesId = source["seriesId"];
	        this.lectureId = source["lectureId"];
	    }
	}
	export class Note {
	    id: string;
	    lectureId: string;
	    content: string;
	    audioTimestamp?: number;
	    pdfPage?: number;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Note(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lectureId = source["lectureId"];
	        this.content = source["content"];
	        this.audioTimestamp = source["audioTimestamp"];
	        this.pdfPage = source["pdfPage"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class OpenDialogFilter {
	    name: string;
	    extensions: string[];
	
	    static createFrom(source: any = {}) {
	        return new OpenDialogFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.extensions = source["extensions"];
	    }
	}
	export class OpenDialogOptions {
	    filters?: OpenDialogFilter[];
	    properties?: string[];
	
	    static createFrom(source: any = {}) {
	        return new OpenDialogOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filters = this.convertValues(source["filters"], OpenDialogFilter);
	        this.properties = source["properties"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PdfComment {
	    id: string;
	    pdfPath: string;
	    lectureId?: string;
	    page: number;
	    xPct: number;
	    yPct: number;
	    content: string;
	    color: string;
	    fontStyle: string;
	    drawingData?: string;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new PdfComment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.pdfPath = source["pdfPath"];
	        this.lectureId = source["lectureId"];
	        this.page = source["page"];
	        this.xPct = source["xPct"];
	        this.yPct = source["yPct"];
	        this.content = source["content"];
	        this.color = source["color"];
	        this.fontStyle = source["fontStyle"];
	        this.drawingData = source["drawingData"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ReviewSchedule {
	    id: string;
	    lectureId: string;
	    nextReviewDate: string;
	    intervalDays: number;
	
	    static createFrom(source: any = {}) {
	        return new ReviewSchedule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lectureId = source["lectureId"];
	        this.nextReviewDate = source["nextReviewDate"];
	        this.intervalDays = source["intervalDays"];
	    }
	}
	export class Series {
	    id: string;
	    title: string;
	    scholar: string;
	    topic: string;
	    description: string;
	    totalLectures: number;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Series(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.scholar = source["scholar"];
	        this.topic = source["topic"];
	        this.description = source["description"];
	        this.totalLectures = source["totalLectures"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class SeriesPacingNextLecture {
	    id: string;
	    title: string;
	    audioPath?: string;
	    pdfPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new SeriesPacingNextLecture(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.audioPath = source["audioPath"];
	        this.pdfPath = source["pdfPath"];
	    }
	}
	export class SeriesPacingInfo {
	    seriesId: string;
	    title: string;
	    scholar: string;
	    topic: string;
	    totalLectures: number;
	    completedLectures: number;
	    completionPct: number;
	    targetPerWeek: number;
	    nextLecture?: SeriesPacingNextLecture;
	
	    static createFrom(source: any = {}) {
	        return new SeriesPacingInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.seriesId = source["seriesId"];
	        this.title = source["title"];
	        this.scholar = source["scholar"];
	        this.topic = source["topic"];
	        this.totalLectures = source["totalLectures"];
	        this.completedLectures = source["completedLectures"];
	        this.completionPct = source["completionPct"];
	        this.targetPerWeek = source["targetPerWeek"];
	        this.nextLecture = this.convertValues(source["nextLecture"], SeriesPacingNextLecture);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class StudySession {
	    id: string;
	    lectureId: string;
	    startTime: string;
	    endTime: string;
	    duration: number;
	
	    static createFrom(source: any = {}) {
	        return new StudySession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.lectureId = source["lectureId"];
	        this.startTime = source["startTime"];
	        this.endTime = source["endTime"];
	        this.duration = source["duration"];
	    }
	}
	export class StudyStats {
	    totalSeries: number;
	    totalLectures: number;
	    completedLectures: number;
	    totalStudyTimeMinutes: number;
	    currentStreak: number;
	    longestStreak: number;
	    todayMinutes: number;
	    weekMinutes: number;
	    recentSessions: StudySession[];
	    weeklyBreakdown?: DailyStudyBreakdown[];
	
	    static createFrom(source: any = {}) {
	        return new StudyStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalSeries = source["totalSeries"];
	        this.totalLectures = source["totalLectures"];
	        this.completedLectures = source["completedLectures"];
	        this.totalStudyTimeMinutes = source["totalStudyTimeMinutes"];
	        this.currentStreak = source["currentStreak"];
	        this.longestStreak = source["longestStreak"];
	        this.todayMinutes = source["todayMinutes"];
	        this.weekMinutes = source["weekMinutes"];
	        this.recentSessions = this.convertValues(source["recentSessions"], StudySession);
	        this.weeklyBreakdown = this.convertValues(source["weeklyBreakdown"], DailyStudyBreakdown);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Surah {
	    id: number;
	    name_arabic: string;
	    name_simple: string;
	    name_english: string;
	    revelation_place: string;
	    verses_count: number;
	
	    static createFrom(source: any = {}) {
	        return new Surah(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name_arabic = source["name_arabic"];
	        this.name_simple = source["name_simple"];
	        this.name_english = source["name_english"];
	        this.revelation_place = source["revelation_place"];
	        this.verses_count = source["verses_count"];
	    }
	}
	export class Tag {
	    id: string;
	    name: string;
	    category: string;
	
	    static createFrom(source: any = {}) {
	        return new Tag(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	    }
	}

}

