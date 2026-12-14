export namespace app {
	
	export class AppVersionInfo {
	    version: string;
	    platform: string;
	    defaultManifestUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new AppVersionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.platform = source["platform"];
	        this.defaultManifestUrl = source["defaultManifestUrl"];
	    }
	}
	export class AppearanceSettings {
	    themeId: string;
	    editorFont: string;
	    previewFont: string;
	    editorFontSize: number;
	    editorLineHeight: number;
	    fontLigatures: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppearanceSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.themeId = source["themeId"];
	        this.editorFont = source["editorFont"];
	        this.previewFont = source["previewFont"];
	        this.editorFontSize = source["editorFontSize"];
	        this.editorLineHeight = source["editorLineHeight"];
	        this.fontLigatures = source["fontLigatures"];
	    }
	}
	export class FileContent {
	    path: string;
	    name: string;
	    content: string;
	    modifiedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new FileContent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.content = source["content"];
	        this.modifiedAt = source["modifiedAt"];
	    }
	}
	export class FileNode {
	    name: string;
	    path: string;
	    isDir: boolean;
	    extension?: string;
	    children?: FileNode[];
	
	    static createFrom(source: any = {}) {
	        return new FileNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.extension = source["extension"];
	        this.children = this.convertValues(source["children"], FileNode);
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
	export class HTMLExportOptions {
	    title: string;
	    subtitle?: string;
	    author?: string;
	    includeMath: boolean;
	    includeToc: boolean;
	    theme: string;
	    sourcePath?: string;
	
	    static createFrom(source: any = {}) {
	        return new HTMLExportOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.subtitle = source["subtitle"];
	        this.author = source["author"];
	        this.includeMath = source["includeMath"];
	        this.includeToc = source["includeToc"];
	        this.theme = source["theme"];
	        this.sourcePath = source["sourcePath"];
	    }
	}
	export class PDFBrowserStatus {
	    found: boolean;
	    path: string;
	    name: string;
	    isWslWindows?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PDFBrowserStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.isWslWindows = source["isWslWindows"];
	    }
	}
	export class PDFExportOptions {
	    title: string;
	    subtitle?: string;
	    author?: string;
	    date?: string;
	    includeToc: boolean;
	    includeCover: boolean;
	    includeMath: boolean;
	    pageSize?: string;
	    browserOverride?: string;
	    sourcePath?: string;
	
	    static createFrom(source: any = {}) {
	        return new PDFExportOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.subtitle = source["subtitle"];
	        this.author = source["author"];
	        this.date = source["date"];
	        this.includeToc = source["includeToc"];
	        this.includeCover = source["includeCover"];
	        this.includeMath = source["includeMath"];
	        this.pageSize = source["pageSize"];
	        this.browserOverride = source["browserOverride"];
	        this.sourcePath = source["sourcePath"];
	    }
	}
	export class WorkspaceInfo {
	    root: string;
	    name: string;
	    files: FileNode[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.root = source["root"];
	        this.name = source["name"];
	        this.files = this.convertValues(source["files"], FileNode);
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

}

export namespace git {
	
	export class BranchInfo {
	    name: string;
	    current: boolean;
	    upstream?: string;
	    lastCommit?: string;
	
	    static createFrom(source: any = {}) {
	        return new BranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.current = source["current"];
	        this.upstream = source["upstream"];
	        this.lastCommit = source["lastCommit"];
	    }
	}
	export class CommitInfo {
	    hash: string;
	    shortHash: string;
	    subject: string;
	    author: string;
	    date: string;
	
	    static createFrom(source: any = {}) {
	        return new CommitInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.shortHash = source["shortHash"];
	        this.subject = source["subject"];
	        this.author = source["author"];
	        this.date = source["date"];
	    }
	}
	export class CreatePRRequest {
	    title: string;
	    description: string;
	    sourceBranch: string;
	    targetBranch: string;
	    draft: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreatePRRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.description = source["description"];
	        this.sourceBranch = source["sourceBranch"];
	        this.targetBranch = source["targetBranch"];
	        this.draft = source["draft"];
	    }
	}
	export class FileDiff {
	    path: string;
	    original: string;
	    modified: string;
	    originalLabel: string;
	    modifiedLabel: string;
	    staged: boolean;
	    isBinary: boolean;
	    isNew: boolean;
	    isDeleted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.original = source["original"];
	        this.modified = source["modified"];
	        this.originalLabel = source["originalLabel"];
	        this.modifiedLabel = source["modifiedLabel"];
	        this.staged = source["staged"];
	        this.isBinary = source["isBinary"];
	        this.isNew = source["isNew"];
	        this.isDeleted = source["isDeleted"];
	    }
	}
	export class FileStatus {
	    path: string;
	    workspacePath?: string;
	    origPath?: string;
	    index: string;
	    workDir: string;
	    staged: boolean;
	    unstaged: boolean;
	    untracked: boolean;
	    conflict: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.workspacePath = source["workspacePath"];
	        this.origPath = source["origPath"];
	        this.index = source["index"];
	        this.workDir = source["workDir"];
	        this.staged = source["staged"];
	        this.unstaged = source["unstaged"];
	        this.untracked = source["untracked"];
	        this.conflict = source["conflict"];
	    }
	}
	export class PullRequest {
	    number: number;
	    title: string;
	    description: string;
	    state: string;
	    author: string;
	    sourceBranch: string;
	    targetBranch: string;
	    url: string;
	    draft: boolean;
	    updatedAt: string;
	    headSha?: string;
	
	    static createFrom(source: any = {}) {
	        return new PullRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.number = source["number"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.state = source["state"];
	        this.author = source["author"];
	        this.sourceBranch = source["sourceBranch"];
	        this.targetBranch = source["targetBranch"];
	        this.url = source["url"];
	        this.draft = source["draft"];
	        this.updatedAt = source["updatedAt"];
	        this.headSha = source["headSha"];
	    }
	}
	export class RemoteInfo {
	    provider: string;
	    host: string;
	    apiHost: string;
	    apiBaseUrl: string;
	    owner: string;
	    repo: string;
	    projectPath: string;
	    webUrl: string;
	    hasToken: boolean;
	    crossHostOverride?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RemoteInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.host = source["host"];
	        this.apiHost = source["apiHost"];
	        this.apiBaseUrl = source["apiBaseUrl"];
	        this.owner = source["owner"];
	        this.repo = source["repo"];
	        this.projectPath = source["projectPath"];
	        this.webUrl = source["webUrl"];
	        this.hasToken = source["hasToken"];
	        this.crossHostOverride = source["crossHostOverride"];
	    }
	}
	export class RepoSummary {
	    gitAvailable: boolean;
	    isRepo: boolean;
	    root: string;
	    branch: string;
	    upstream?: string;
	    ahead: number;
	    behind: number;
	    detached: boolean;
	    remoteName?: string;
	    remoteUrl?: string;
	    files: FileStatus[];
	    clean: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RepoSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gitAvailable = source["gitAvailable"];
	        this.isRepo = source["isRepo"];
	        this.root = source["root"];
	        this.branch = source["branch"];
	        this.upstream = source["upstream"];
	        this.ahead = source["ahead"];
	        this.behind = source["behind"];
	        this.detached = source["detached"];
	        this.remoteName = source["remoteName"];
	        this.remoteUrl = source["remoteUrl"];
	        this.files = this.convertValues(source["files"], FileStatus);
	        this.clean = source["clean"];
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
	export class ReviewComment {
	    id: string;
	    path: string;
	    line: number;
	    side: string;
	    author: string;
	    body: string;
	    createdAt: string;
	    resolved: boolean;
	    discussionId?: string;
	    url?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReviewComment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.path = source["path"];
	        this.line = source["line"];
	        this.side = source["side"];
	        this.author = source["author"];
	        this.body = source["body"];
	        this.createdAt = source["createdAt"];
	        this.resolved = source["resolved"];
	        this.discussionId = source["discussionId"];
	        this.url = source["url"];
	    }
	}

}

export namespace license {
	
	export class License {
	    id: string;
	    organization: string;
	    seatEmail?: string;
	    seats: number;
	    features: string[];
	    // Go type: time
	    issuedAt: any;
	    // Go type: time
	    expiresAt: any;
	
	    static createFrom(source: any = {}) {
	        return new License(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.organization = source["organization"];
	        this.seatEmail = source["seatEmail"];
	        this.seats = source["seats"];
	        this.features = source["features"];
	        this.issuedAt = this.convertValues(source["issuedAt"], null);
	        this.expiresAt = this.convertValues(source["expiresAt"], null);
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
	export class Status {
	    valid: boolean;
	    mode: string;
	    license?: License;
	    filePath?: string;
	    error?: string;
	    daysRemaining: number;
	    features: string[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.valid = source["valid"];
	        this.mode = source["mode"];
	        this.license = this.convertValues(source["license"], License);
	        this.filePath = source["filePath"];
	        this.error = source["error"];
	        this.daysRemaining = source["daysRemaining"];
	        this.features = source["features"];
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

}

export namespace snippets {
	
	export class CodeNote {
	    id: string;
	    title: string;
	    language: string;
	    code: string;
	    description: string;
	    tags: string[];
	    pinned: boolean;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new CodeNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.language = source["language"];
	        this.code = source["code"];
	        this.description = source["description"];
	        this.tags = source["tags"];
	        this.pinned = source["pinned"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Snippet {
	    id: string;
	    title: string;
	    trigger: string;
	    language: string;
	    body: string;
	    description?: string;
	    tags?: string[];
	    scope: string;
	    filePath?: string;
	    format?: string;
	
	    static createFrom(source: any = {}) {
	        return new Snippet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.trigger = source["trigger"];
	        this.language = source["language"];
	        this.body = source["body"];
	        this.description = source["description"];
	        this.tags = source["tags"];
	        this.scope = source["scope"];
	        this.filePath = source["filePath"];
	        this.format = source["format"];
	    }
	}
	export class TagCount {
	    tag: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new TagCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tag = source["tag"];
	        this.count = source["count"];
	    }
	}

}

export namespace updater {
	
	export class Artifact {
	    url: string;
	    sha256: string;
	    size?: number;
	    kind?: string;
	
	    static createFrom(source: any = {}) {
	        return new Artifact(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.sha256 = source["sha256"];
	        this.size = source["size"];
	        this.kind = source["kind"];
	    }
	}
	export class DownloadResult {
	    version: string;
	    filePath: string;
	    sha256: string;
	    size: number;
	    verified: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DownloadResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.filePath = source["filePath"];
	        this.sha256 = source["sha256"];
	        this.size = source["size"];
	        this.verified = source["verified"];
	    }
	}
	export class UpdateCheckResult {
	    currentVersion: string;
	    latestVersion: string;
	    updateAvailable: boolean;
	    platform: string;
	    publishedAt?: string;
	    releaseNotes?: string;
	    manifestUrl: string;
	    artifact?: Artifact;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.platform = source["platform"];
	        this.publishedAt = source["publishedAt"];
	        this.releaseNotes = source["releaseNotes"];
	        this.manifestUrl = source["manifestUrl"];
	        this.artifact = this.convertValues(source["artifact"], Artifact);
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

}

export namespace workspace {
	
	export class ExportDefaults {
	    theme: string;
	    pageSize: string;
	    author?: string;
	    includeCover: boolean;
	    includeToc: boolean;
	    includeMath: boolean;
	    customCss?: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportDefaults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.pageSize = source["pageSize"];
	        this.author = source["author"];
	        this.includeCover = source["includeCover"];
	        this.includeToc = source["includeToc"];
	        this.includeMath = source["includeMath"];
	        this.customCss = source["customCss"];
	    }
	}
	export class FormattingRules {
	    tabSize: number;
	    insertSpaces: boolean;
	    lineWrapping: boolean;
	    trimTrailingWhitespace: boolean;
	    insertFinalNewline: boolean;
	    maxLineLength?: number;
	
	    static createFrom(source: any = {}) {
	        return new FormattingRules(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tabSize = source["tabSize"];
	        this.insertSpaces = source["insertSpaces"];
	        this.lineWrapping = source["lineWrapping"];
	        this.trimTrailingWhitespace = source["trimTrailingWhitespace"];
	        this.insertFinalNewline = source["insertFinalNewline"];
	        this.maxLineLength = source["maxLineLength"];
	    }
	}
	export class ReviewSettings {
	    provider?: string;
	    baseUrl?: string;
	    defaultTarget?: string;
	
	    static createFrom(source: any = {}) {
	        return new ReviewSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.baseUrl = source["baseUrl"];
	        this.defaultTarget = source["defaultTarget"];
	    }
	}
	export class TeamConfig {
	    initialized: boolean;
	    configPath?: string;
	    name?: string;
	    formatting: FormattingRules;
	    export: ExportDefaults;
	    review: ReviewSettings;
	    templates: string[];
	    teamSnippetCount: number;
	
	    static createFrom(source: any = {}) {
	        return new TeamConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.initialized = source["initialized"];
	        this.configPath = source["configPath"];
	        this.name = source["name"];
	        this.formatting = this.convertValues(source["formatting"], FormattingRules);
	        this.export = this.convertValues(source["export"], ExportDefaults);
	        this.review = this.convertValues(source["review"], ReviewSettings);
	        this.templates = source["templates"];
	        this.teamSnippetCount = source["teamSnippetCount"];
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

}

