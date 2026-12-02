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

