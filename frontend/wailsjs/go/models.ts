export namespace models {
	
	export class ClipboardItem {
	    id: number;
	    content: string;
	    contentType: string;
	    createdAt: string;
	    preview: string;
	
	    static createFrom(source: any = {}) {
	        return new ClipboardItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.content = source["content"];
	        this.contentType = source["contentType"];
	        this.createdAt = source["createdAt"];
	        this.preview = source["preview"];
	    }
	}

}

