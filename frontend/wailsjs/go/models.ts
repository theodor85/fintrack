export namespace view {
	
	export class AccountCreateRequest {
	    name: string;
	    accountType: string;
	    currencyId: number;
	    parentId?: number;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountCreateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.accountType = source["accountType"];
	        this.currencyId = source["currencyId"];
	        this.parentId = source["parentId"];
	        this.description = source["description"];
	    }
	}
	export class AccountView {
	    id: number;
	    code: string;
	    name: string;
	    accountType: string;
	    currencyCode: string;
	    currencyId: number;
	    parentId?: number;
	    parentName?: string;
	    description: string;
	    isActive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AccountView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.accountType = source["accountType"];
	        this.currencyCode = source["currencyCode"];
	        this.currencyId = source["currencyId"];
	        this.parentId = source["parentId"];
	        this.parentName = source["parentName"];
	        this.description = source["description"];
	        this.isActive = source["isActive"];
	    }
	}
	export class AccountGroupView {
	    accountType: string;
	    accountTypeName: string;
	    accounts: AccountView[];
	
	    static createFrom(source: any = {}) {
	        return new AccountGroupView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accountType = source["accountType"];
	        this.accountTypeName = source["accountTypeName"];
	        this.accounts = this.convertValues(source["accounts"], AccountView);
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
	export class AccountUpdateRequest {
	    id: number;
	    name: string;
	    currencyId: number;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountUpdateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.currencyId = source["currencyId"];
	        this.description = source["description"];
	    }
	}
	
	export class CurrencyView {
	    id: number;
	    code: string;
	    name: string;
	    symbol: string;
	
	    static createFrom(source: any = {}) {
	        return new CurrencyView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.symbol = source["symbol"];
	    }
	}

}

