export namespace account {
	
	export class User {
	    id: string;
	    name: string;
	    displayName: string;
	    role: string;
	    salt: string;
	    hash: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    lastLoginAt: any;
	    disabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.displayName = source["displayName"];
	        this.role = source["role"];
	        this.salt = source["salt"];
	        this.hash = source["hash"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.lastLoginAt = this.convertValues(source["lastLoginAt"], null);
	        this.disabled = source["disabled"];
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

export namespace agent {
	
	export class TokenUsage {
	    input: number;
	    output: number;
	    reasoning: number;
	    cached: number;
	
	    static createFrom(source: any = {}) {
	        return new TokenUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.input = source["input"];
	        this.output = source["output"];
	        this.reasoning = source["reasoning"];
	        this.cached = source["cached"];
	    }
	}
	export class ToolCall {
	    id: string;
	    name: string;
	    input: string;
	
	    static createFrom(source: any = {}) {
	        return new ToolCall(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.input = source["input"];
	    }
	}
	export class Message {
	    id: string;
	    role: string;
	    content: string;
	    toolCalls?: ToolCall[];
	    toolCallId?: string;
	    model?: string;
	    tokens?: TokenUsage;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.role = source["role"];
	        this.content = source["content"];
	        this.toolCalls = this.convertValues(source["toolCalls"], ToolCall);
	        this.toolCallId = source["toolCallId"];
	        this.model = source["model"];
	        this.tokens = this.convertValues(source["tokens"], TokenUsage);
	        this.createdAt = this.convertValues(source["createdAt"], null);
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
	export class RewindPoint {
	    lineIndex: number;
	    messageId: string;
	    preview: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RewindPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lineIndex = source["lineIndex"];
	        this.messageId = source["messageId"];
	        this.preview = source["preview"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class Tab {
	    id: string;
	    title: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Tab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.active = source["active"];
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

export namespace approval {
	
	export class Rule {
	    name: string;
	    hookPoint: string;
	    scope: string;
	    match?: string;
	    inputContains?: string;
	    verdict: string;
	    replacement?: string;
	    reason?: string;
	    disabled?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Rule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.hookPoint = source["hookPoint"];
	        this.scope = source["scope"];
	        this.match = source["match"];
	        this.inputContains = source["inputContains"];
	        this.verdict = source["verdict"];
	        this.replacement = source["replacement"];
	        this.reason = source["reason"];
	        this.disabled = source["disabled"];
	    }
	}

}

export namespace daily {
	
	export class CustomSource {
	    name: string;
	    url: string;
	    disabled?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CustomSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.url = source["url"];
	        this.disabled = source["disabled"];
	    }
	}
	export class Report {
	    day: string;
	    content: string;
	    itemCount: number;
	    sources: string;
	    generatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.content = source["content"];
	        this.itemCount = source["itemCount"];
	        this.sources = source["sources"];
	        this.generatedAt = source["generatedAt"];
	    }
	}
	export class Template {
	    header?: string;
	    empty?: string;
	    sectionFormat?: string;
	    itemFormat?: string;
	    footer?: string;
	
	    static createFrom(source: any = {}) {
	        return new Template(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.header = source["header"];
	        this.empty = source["empty"];
	        this.sectionFormat = source["sectionFormat"];
	        this.itemFormat = source["itemFormat"];
	        this.footer = source["footer"];
	    }
	}

}

export namespace heartbeat {
	
	export class JobStatus {
	    name: string;
	    interval: string;
	    // Go type: time
	    lastRun: any;
	    lastError?: string;
	
	    static createFrom(source: any = {}) {
	        return new JobStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.interval = source["interval"];
	        this.lastRun = this.convertValues(source["lastRun"], null);
	        this.lastError = source["lastError"];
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

export namespace kb {
	
	export class Doc {
	    id: number;
	    name: string;
	    source: string;
	    chunkCount: number;
	    dim: number;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Doc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.source = source["source"];
	        this.chunkCount = source["chunkCount"];
	        this.dim = source["dim"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Hit {
	    docName: string;
	    seq: number;
	    text: string;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new Hit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.docName = source["docName"];
	        this.seq = source["seq"];
	        this.text = source["text"];
	        this.score = source["score"];
	    }
	}

}

export namespace main {
	
	export class MemoryExportResult {
	    count: number;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new MemoryExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.path = source["path"];
	    }
	}

}

export namespace mcpclient {
	
	export class Config {
	    name: string;
	    command: string;
	    args?: string[];
	    env?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.env = source["env"];
	    }
	}

}

export namespace memory {
	
	export class Hit {
	    layer: string;
	    section: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Hit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.layer = source["layer"];
	        this.section = source["section"];
	        this.text = source["text"];
	    }
	}
	export class Revision {
	    id: string;
	    layer: string;
	    op: string;
	    section: string;
	    text: string;
	    createdAt: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new Revision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.layer = source["layer"];
	        this.op = source["op"];
	        this.section = source["section"];
	        this.text = source["text"];
	        this.createdAt = source["createdAt"];
	        this.status = source["status"];
	    }
	}

}

export namespace ota {
	
	export class Manifest {
	    version: string;
	    url: string;
	    sha256: string;
	    notes: string;
	    signature?: string;
	
	    static createFrom(source: any = {}) {
	        return new Manifest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.url = source["url"];
	        this.sha256 = source["sha256"];
	        this.notes = source["notes"];
	        this.signature = source["signature"];
	    }
	}

}

export namespace provider {
	
	export class ProviderConfig {
	    id: string;
	    name: string;
	    wire: string;
	    baseUrl: string;
	    model: string;
	
	    static createFrom(source: any = {}) {
	        return new ProviderConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.wire = source["wire"];
	        this.baseUrl = source["baseUrl"];
	        this.model = source["model"];
	    }
	}

}

export namespace search {
	
	export class Hit {
	    tabId: string;
	    role: string;
	    snippet: string;
	    // Go type: time
	    at: any;
	
	    static createFrom(source: any = {}) {
	        return new Hit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tabId = source["tabId"];
	        this.role = source["role"];
	        this.snippet = source["snippet"];
	        this.at = this.convertValues(source["at"], null);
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
	export class Result {
	    query: string;
	    total: number;
	    groups: Record<string, Array<Hit>>;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.total = source["total"];
	        this.groups = this.convertValues(source["groups"], Array<Hit>, true);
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

export namespace skills {
	
	export class Skill {
	    name: string;
	    description: string;
	    path: string;
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Skill(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.path = source["path"];
	        this.enabled = source["enabled"];
	    }
	}

}

export namespace store {
	
	export class CatalogSession {
	    SessionID: string;
	    TabID: string;
	    Title: string;
	    Pinned: boolean;
	    Folded: boolean;
	    UpdatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.SessionID = source["SessionID"];
	        this.TabID = source["TabID"];
	        this.Title = source["Title"];
	        this.Pinned = source["Pinned"];
	        this.Folded = source["Folded"];
	        this.UpdatedAt = source["UpdatedAt"];
	    }
	}
	export class UsageDay {
	    day: string;
	    model: string;
	    inputTokens: number;
	    outputTokens: number;
	    reasoningTokens: number;
	
	    static createFrom(source: any = {}) {
	        return new UsageDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.day = source["day"];
	        this.model = source["model"];
	        this.inputTokens = source["inputTokens"];
	        this.outputTokens = source["outputTokens"];
	        this.reasoningTokens = source["reasoningTokens"];
	    }
	}

}

export namespace telemetry {
	
	export class Event {
	    name: string;
	    at: number;
	    tab?: string;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.at = source["at"];
	        this.tab = source["tab"];
	    }
	}
	export class Summary {
	    enabled: boolean;
	    total: number;
	    byName: Record<string, number>;
	    byDay: Record<string, number>;
	    recent: Event[];
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.total = source["total"];
	        this.byName = source["byName"];
	        this.byDay = source["byDay"];
	        this.recent = this.convertValues(source["recent"], Event);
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

