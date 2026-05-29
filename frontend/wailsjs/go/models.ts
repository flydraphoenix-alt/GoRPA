export namespace models {
	
	export class OnErrorConfig {
	    action: string;
	    target?: string;
	
	    static createFrom(source: any = {}) {
	        return new OnErrorConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.action = source["action"];
	        this.target = source["target"];
	    }
	}
	export class Step {
	    id: string;
	    action: string;
	    params: Record<string, any>;
	    output?: Record<string, string>;
	    retry?: number;
	    retry_interval?: number;
	    on_error?: OnErrorConfig;
	    if?: string;
	    else?: boolean;
	    loop?: any;
	    break?: boolean;
	    continue?: boolean;
	    steps?: Step[];
	    else_steps?: Step[];
	
	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.action = source["action"];
	        this.params = source["params"];
	        this.output = source["output"];
	        this.retry = source["retry"];
	        this.retry_interval = source["retry_interval"];
	        this.on_error = this.convertValues(source["on_error"], OnErrorConfig);
	        this.if = source["if"];
	        this.else = source["else"];
	        this.loop = source["loop"];
	        this.break = source["break"];
	        this.continue = source["continue"];
	        this.steps = this.convertValues(source["steps"], Step);
	        this.else_steps = this.convertValues(source["else_steps"], Step);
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
	export class Variable {
	    name: string;
	    type: string;
	    default?: any;
	
	    static createFrom(source: any = {}) {
	        return new Variable(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.default = source["default"];
	    }
	}
	export class FlowDefinition {
	    name: string;
	    description?: string;
	    variables?: Record<string, Variable>;
	    steps: Step[];
	
	    static createFrom(source: any = {}) {
	        return new FlowDefinition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.variables = this.convertValues(source["variables"], Variable, true);
	        this.steps = this.convertValues(source["steps"], Step);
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
	export class FlowStatus {
	    running: boolean;
	    paused: boolean;
	    current_step_id?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new FlowStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.paused = source["paused"];
	        this.current_step_id = source["current_step_id"];
	        this.message = source["message"];
	    }
	}
	export class Locator {
	    strategy: string;
	    value: string;
	    frame?: string;
	    window?: string;
	    index?: number;
	    z_index?: number;
	
	    static createFrom(source: any = {}) {
	        return new Locator(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.strategy = source["strategy"];
	        this.value = source["value"];
	        this.frame = source["frame"];
	        this.window = source["window"];
	        this.index = source["index"];
	        this.z_index = source["z_index"];
	    }
	}
	export class LogEntry {
	    step_id: string;
	    action: string;
	    detail?: string;
	    status: string;
	    timestamp: number;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.step_id = source["step_id"];
	        this.action = source["action"];
	        this.detail = source["detail"];
	        this.status = source["status"];
	        this.timestamp = source["timestamp"];
	    }
	}
	
	

}

