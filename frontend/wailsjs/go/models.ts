export namespace app {
	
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

