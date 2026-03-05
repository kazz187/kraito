export namespace librarypath {
	
	export class LibraryPath {
	    ID: number;
	    Path: string;
	    Enabled: number;
	    CreatedAt: string;
	    UpdatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new LibraryPath(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Path = source["Path"];
	        this.Enabled = source["Enabled"];
	        this.CreatedAt = source["CreatedAt"];
	        this.UpdatedAt = source["UpdatedAt"];
	    }
	}

}

export namespace track {
	
	export class TrackFile {
	    ID: number;
	    AudioHash: string;
	    FilePath: string;
	    FileName: string;
	    FileSize: number;
	    FileModifiedAt: string;
	    Title?: string;
	    Artist?: string;
	    Album?: string;
	    AlbumArtist?: string;
	    Genre?: string;
	    Year?: number;
	    TrackNumber?: number;
	    BPM?: number;
	    Key?: string;
	    Bitrate?: number;
	    SampleRate?: number;
	    Channels?: number;
	    Comment?: string;
	    Label?: string;
	    Remixer?: string;
	    HasArtwork: number;
	    CreatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new TrackFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.AudioHash = source["AudioHash"];
	        this.FilePath = source["FilePath"];
	        this.FileName = source["FileName"];
	        this.FileSize = source["FileSize"];
	        this.FileModifiedAt = source["FileModifiedAt"];
	        this.Title = source["Title"];
	        this.Artist = source["Artist"];
	        this.Album = source["Album"];
	        this.AlbumArtist = source["AlbumArtist"];
	        this.Genre = source["Genre"];
	        this.Year = source["Year"];
	        this.TrackNumber = source["TrackNumber"];
	        this.BPM = source["BPM"];
	        this.Key = source["Key"];
	        this.Bitrate = source["Bitrate"];
	        this.SampleRate = source["SampleRate"];
	        this.Channels = source["Channels"];
	        this.Comment = source["Comment"];
	        this.Label = source["Label"];
	        this.Remixer = source["Remixer"];
	        this.HasArtwork = source["HasArtwork"];
	        this.CreatedAt = source["CreatedAt"];
	    }
	}
	export class DuplicateGroup {
	    AudioHash: string;
	    Files: TrackFile[];
	
	    static createFrom(source: any = {}) {
	        return new DuplicateGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.AudioHash = source["AudioHash"];
	        this.Files = this.convertValues(source["Files"], TrackFile);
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
	
	export class TrackFilter {
	    query: string;
	    bpmMin?: number;
	    bpmMax?: number;
	    keys: string[];
	    genres: string[];
	    minRating?: number;
	    sortField: string;
	    sortAsc: boolean;
	    offset: number;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new TrackFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.query = source["query"];
	        this.bpmMin = source["bpmMin"];
	        this.bpmMax = source["bpmMax"];
	        this.keys = source["keys"];
	        this.genres = source["genres"];
	        this.minRating = source["minRating"];
	        this.sortField = source["sortField"];
	        this.sortAsc = source["sortAsc"];
	        this.offset = source["offset"];
	        this.limit = source["limit"];
	    }
	}
	export class TrackWithFile {
	    audioHash: string;
	    durationMs?: number;
	    rating: number;
	    color: string;
	    energy: number;
	    trackCreatedAt: string;
	    trackUpdatedAt: string;
	    fileId: number;
	    filePath: string;
	    fileName: string;
	    fileSize: number;
	    fileModifiedAt: string;
	    title?: string;
	    artist?: string;
	    album?: string;
	    albumArtist?: string;
	    genre?: string;
	    year?: number;
	    trackNumber?: number;
	    bpm?: number;
	    key?: string;
	    bitrate?: number;
	    sampleRate?: number;
	    channels?: number;
	    comment?: string;
	    label?: string;
	    remixer?: string;
	    hasArtwork: number;
	    fileCreatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new TrackWithFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.audioHash = source["audioHash"];
	        this.durationMs = source["durationMs"];
	        this.rating = source["rating"];
	        this.color = source["color"];
	        this.energy = source["energy"];
	        this.trackCreatedAt = source["trackCreatedAt"];
	        this.trackUpdatedAt = source["trackUpdatedAt"];
	        this.fileId = source["fileId"];
	        this.filePath = source["filePath"];
	        this.fileName = source["fileName"];
	        this.fileSize = source["fileSize"];
	        this.fileModifiedAt = source["fileModifiedAt"];
	        this.title = source["title"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.albumArtist = source["albumArtist"];
	        this.genre = source["genre"];
	        this.year = source["year"];
	        this.trackNumber = source["trackNumber"];
	        this.bpm = source["bpm"];
	        this.key = source["key"];
	        this.bitrate = source["bitrate"];
	        this.sampleRate = source["sampleRate"];
	        this.channels = source["channels"];
	        this.comment = source["comment"];
	        this.label = source["label"];
	        this.remixer = source["remixer"];
	        this.hasArtwork = source["hasArtwork"];
	        this.fileCreatedAt = source["fileCreatedAt"];
	    }
	}
	export class TrackListResult {
	    tracks: TrackWithFile[];
	    totalCount: number;
	
	    static createFrom(source: any = {}) {
	        return new TrackListResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracks = this.convertValues(source["tracks"], TrackWithFile);
	        this.totalCount = source["totalCount"];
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
	export class TrackUpdate {
	    audioHash: string;
	    rating: number;
	    color: string;
	    energy: number;
	
	    static createFrom(source: any = {}) {
	        return new TrackUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.audioHash = source["audioHash"];
	        this.rating = source["rating"];
	        this.color = source["color"];
	        this.energy = source["energy"];
	    }
	}

}

export namespace waveform {
	
	export class WaveformResponse {
	    audioHash: string;
	    overviewData: number[];
	    sampleCount: number;
	
	    static createFrom(source: any = {}) {
	        return new WaveformResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.audioHash = source["audioHash"];
	        this.overviewData = source["overviewData"];
	        this.sampleCount = source["sampleCount"];
	    }
	}

}

