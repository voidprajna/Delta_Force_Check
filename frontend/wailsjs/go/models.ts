export namespace main {
	
	export class CheckItem {
	    id: string;
	    name: string;
	    category: string;
	    status: string;
	    detail: string;
	    solution: string;
	
	    static createFrom(source: any = {}) {
	        return new CheckItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	        this.solution = source["solution"];
	    }
	}
	export class SystemInfo {
	    os: string;
	    architecture: string;
	    hostname: string;
	    username: string;
	    cpu: string;
	    cpuCores: number;
	    memory: string;
	    gpu: string;
	
	    static createFrom(source: any = {}) {
	        return new SystemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.architecture = source["architecture"];
	        this.hostname = source["hostname"];
	        this.username = source["username"];
	        this.cpu = source["cpu"];
	        this.cpuCores = source["cpuCores"];
	        this.memory = source["memory"];
	        this.gpu = source["gpu"];
	    }
	}
	export class Summary {
	    total: number;
	    pass: number;
	    warning: number;
	    danger: number;
	    info: number;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.pass = source["pass"];
	        this.warning = source["warning"];
	        this.danger = source["danger"];
	        this.info = source["info"];
	        this.score = source["score"];
	    }
	}
	export class CheckResult {
	    items: CheckItem[];
	    summary: Summary;
	    checkedAt: string;
	    systemInfo: SystemInfo;
	
	    static createFrom(source: any = {}) {
	        return new CheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CheckItem);
	        this.summary = this.convertValues(source["summary"], Summary);
	        this.checkedAt = source["checkedAt"];
	        this.systemInfo = this.convertValues(source["systemInfo"], SystemInfo);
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

