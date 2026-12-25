export namespace bridge {
	
	export class ExecOptions {
	    PidFile: string;
	    LogFile: string;
	    StopOutputKeyword: string;
	    WorkingDirectory: string;
	    Env: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new ExecOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PidFile = source["PidFile"];
	        this.LogFile = source["LogFile"];
	        this.StopOutputKeyword = source["StopOutputKeyword"];
	        this.WorkingDirectory = source["WorkingDirectory"];
	        this.Env = source["Env"];
	    }
	}
	export class FlagResult {
	    flag: boolean;
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new FlagResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.flag = source["flag"];
	        this.data = source["data"];
	    }
	}
	export class HTTPResult {
	    flag: boolean;
	    status: number;
	    headers: Record<string, Array<string>>;
	    body: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new HTTPResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.flag = source["flag"];
	        this.status = source["status"];
	        this.headers = source["headers"];
	        this.body = source["body"];
	        this.url = source["url"];
	    }
	}
	export class IOOptions {
	    Mode: string;
	    Range: string;
	
	    static createFrom(source: any = {}) {
	        return new IOOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Mode = source["Mode"];
	        this.Range = source["Range"];
	    }
	}
	export class InterfaceAddress {
	    name: string;
	    address: string;
	    family: string;
	    internal: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InterfaceAddress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.family = source["family"];
	        this.internal = source["internal"];
	    }
	}
	export class InterfaceAddressesResult {
	    flag: boolean;
	    data: InterfaceAddress[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new InterfaceAddressesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.flag = source["flag"];
	        this.data = this.convertValues(source["data"], InterfaceAddress);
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
	export class MenuItem {
	    type: string;
	    text: string;
	    tooltip: string;
	    event: string;
	    children: MenuItem[];
	    hidden: boolean;
	    checked: boolean;
	    checkable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MenuItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.text = source["text"];
	        this.tooltip = source["tooltip"];
	        this.event = source["event"];
	        this.children = this.convertValues(source["children"], MenuItem);
	        this.hidden = source["hidden"];
	        this.checked = source["checked"];
	        this.checkable = source["checkable"];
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
	export class NetOptions {
	    Mode: string;
	    Timeout: number;
	
	    static createFrom(source: any = {}) {
	        return new NetOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Mode = source["Mode"];
	        this.Timeout = source["Timeout"];
	    }
	}
	export class RequestOptions {
	    Proxy: string;
	    Insecure: boolean;
	    Redirect: boolean;
	    Timeout: number;
	    CancelId: string;
	    FileField: string;
	    Sha256: string;
	    Stream: string;
	    Mode: string;
	
	    static createFrom(source: any = {}) {
	        return new RequestOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Proxy = source["Proxy"];
	        this.Insecure = source["Insecure"];
	        this.Redirect = source["Redirect"];
	        this.Timeout = source["Timeout"];
	        this.CancelId = source["CancelId"];
	        this.FileField = source["FileField"];
	        this.Sha256 = source["Sha256"];
	        this.Stream = source["Stream"];
	        this.Mode = source["Mode"];
	    }
	}
	export class ServerOptions {
	    Cert: string;
	    Key: string;
	    StaticPath: string;
	    StaticRoute: string;
	    StaticHeaders: Record<string, string>;
	    UploadPath: string;
	    UploadRoute: string;
	    UploadHeaders: Record<string, string>;
	    MaxUploadSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ServerOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Cert = source["Cert"];
	        this.Key = source["Key"];
	        this.StaticPath = source["StaticPath"];
	        this.StaticRoute = source["StaticRoute"];
	        this.StaticHeaders = source["StaticHeaders"];
	        this.UploadPath = source["UploadPath"];
	        this.UploadRoute = source["UploadRoute"];
	        this.UploadHeaders = source["UploadHeaders"];
	        this.MaxUploadSize = source["MaxUploadSize"];
	    }
	}
	export class TrayContent {
	    icon?: string;
	    title?: string;
	    tooltip?: string;
	
	    static createFrom(source: any = {}) {
	        return new TrayContent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.icon = source["icon"];
	        this.title = source["title"];
	        this.tooltip = source["tooltip"];
	    }
	}

}

