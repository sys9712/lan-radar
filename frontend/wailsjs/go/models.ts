export namespace model {
	
	export class AlertEvent {
	    id: string;
	    type: string;
	    hostId: string;
	    ip: string;
	    mac: string;
	    hostname: string;
	    title: string;
	    message: string;
	    details: string;
	    timestamp: number;
	    read: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AlertEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.hostId = source["hostId"];
	        this.ip = source["ip"];
	        this.mac = source["mac"];
	        this.hostname = source["hostname"];
	        this.title = source["title"];
	        this.message = source["message"];
	        this.details = source["details"];
	        this.timestamp = source["timestamp"];
	        this.read = source["read"];
	    }
	}
	export class DashboardSummary {
	    onlineHosts: number;
	    totalHosts: number;
	    untrustedHosts: number;
	    avgRttMs: number;
	    totalOpenPorts: number;
	    unreadAlerts: number;
	    lastScanAt: number;
	    nextScanAt: number;
	
	    static createFrom(source: any = {}) {
	        return new DashboardSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.onlineHosts = source["onlineHosts"];
	        this.totalHosts = source["totalHosts"];
	        this.untrustedHosts = source["untrustedHosts"];
	        this.avgRttMs = source["avgRttMs"];
	        this.totalOpenPorts = source["totalOpenPorts"];
	        this.unreadAlerts = source["unreadAlerts"];
	        this.lastScanAt = source["lastScanAt"];
	        this.nextScanAt = source["nextScanAt"];
	    }
	}
	export class PortInfo {
	    port: number;
	    protocol: string;
	    service: string;
	    banner: string;
	    httpTitle?: string;
	    tlsCn?: string;
	    tlsExpiresAt?: number;
	    tlsExpiring?: boolean;
	    risk: string;
	    lastSeen: number;
	
	    static createFrom(source: any = {}) {
	        return new PortInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	        this.service = source["service"];
	        this.banner = source["banner"];
	        this.httpTitle = source["httpTitle"];
	        this.tlsCn = source["tlsCn"];
	        this.tlsExpiresAt = source["tlsExpiresAt"];
	        this.tlsExpiring = source["tlsExpiring"];
	        this.risk = source["risk"];
	        this.lastSeen = source["lastSeen"];
	    }
	}
	export class LatencySample {
	    timestamp: number;
	    rttMs: number;
	    lossPct: number;
	
	    static createFrom(source: any = {}) {
	        return new LatencySample(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.rttMs = source["rttMs"];
	        this.lossPct = source["lossPct"];
	    }
	}
	export class Host {
	    id: string;
	    ip: string;
	    mac: string;
	    hostname: string;
	    vendor: string;
	    deviceType: string;
	    customDeviceType: string;
	    trusted: boolean;
	    pinned: boolean;
	    checksTotal: number;
	    checksOnline: number;
	    discoveryInfo: string;
	    customName: string;
	    note: string;
	    online: boolean;
	    rttMs: number;
	    minRttMs: number;
	    maxRttMs: number;
	    lossPct: number;
	    latencyHistory: LatencySample[];
	    ports: PortInfo[];
	    firstSeen: number;
	    lastSeen: number;
	
	    static createFrom(source: any = {}) {
	        return new Host(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.ip = source["ip"];
	        this.mac = source["mac"];
	        this.hostname = source["hostname"];
	        this.vendor = source["vendor"];
	        this.deviceType = source["deviceType"];
	        this.customDeviceType = source["customDeviceType"];
	        this.trusted = source["trusted"];
	        this.pinned = source["pinned"];
	        this.checksTotal = source["checksTotal"];
	        this.checksOnline = source["checksOnline"];
	        this.discoveryInfo = source["discoveryInfo"];
	        this.customName = source["customName"];
	        this.note = source["note"];
	        this.online = source["online"];
	        this.rttMs = source["rttMs"];
	        this.minRttMs = source["minRttMs"];
	        this.maxRttMs = source["maxRttMs"];
	        this.lossPct = source["lossPct"];
	        this.latencyHistory = this.convertValues(source["latencyHistory"], LatencySample);
	        this.ports = this.convertValues(source["ports"], PortInfo);
	        this.firstSeen = source["firstSeen"];
	        this.lastSeen = source["lastSeen"];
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
	
	export class NetworkInterface {
	    name: string;
	    ip: string;
	    cidr: string;
	    subnet: string;
	    mac: string;
	    isDefault: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NetworkInterface(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ip = source["ip"];
	        this.cidr = source["cidr"];
	        this.subnet = source["subnet"];
	        this.mac = source["mac"];
	        this.isDefault = source["isDefault"];
	    }
	}
	
	export class ScanConfig {
	    cidr: string;
	    portPreset: string;
	    customPorts: string;
	    concurrency: number;
	    timeoutMs: number;
	    autoIntervalMin: number;
	    scanOnStartup: boolean;
	    closeToBackground: boolean;
	    launchAtLogin: boolean;
	    enableOsNotify: boolean;
	    notifyNewDevice: boolean;
	    notifyOffline: boolean;
	    offlinePinnedOnly: boolean;
	    notifyPortChange: boolean;
	    notifyIpChange: boolean;
	    webhookUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new ScanConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cidr = source["cidr"];
	        this.portPreset = source["portPreset"];
	        this.customPorts = source["customPorts"];
	        this.concurrency = source["concurrency"];
	        this.timeoutMs = source["timeoutMs"];
	        this.autoIntervalMin = source["autoIntervalMin"];
	        this.scanOnStartup = source["scanOnStartup"];
	        this.closeToBackground = source["closeToBackground"];
	        this.launchAtLogin = source["launchAtLogin"];
	        this.enableOsNotify = source["enableOsNotify"];
	        this.notifyNewDevice = source["notifyNewDevice"];
	        this.notifyOffline = source["notifyOffline"];
	        this.offlinePinnedOnly = source["offlinePinnedOnly"];
	        this.notifyPortChange = source["notifyPortChange"];
	        this.notifyIpChange = source["notifyIpChange"];
	        this.webhookUrl = source["webhookUrl"];
	    }
	}
	export class TracerouteHop {
	    hop: number;
	    ip: string;
	    rttMs: number;
	    timeout: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TracerouteHop(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hop = source["hop"];
	        this.ip = source["ip"];
	        this.rttMs = source["rttMs"];
	        this.timeout = source["timeout"];
	    }
	}
	export class VLANProfile {
	    id: string;
	    vlanId: number;
	    name: string;
	    cidr: string;
	    gateway: string;
	    color: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new VLANProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.vlanId = source["vlanId"];
	        this.name = source["name"];
	        this.cidr = source["cidr"];
	        this.gateway = source["gateway"];
	        this.color = source["color"];
	        this.note = source["note"];
	    }
	}

}

export namespace toolbox {
	
	export class ARPEntry {
	    ip: string;
	    mac: string;
	    vendor: string;
	
	    static createFrom(source: any = {}) {
	        return new ARPEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.mac = source["mac"];
	        this.vendor = source["vendor"];
	    }
	}
	export class InterfaceDetail {
	    name: string;
	    up: boolean;
	    loopback: boolean;
	    mtu: number;
	    mac: string;
	    ipv4: string[];
	    ipv6: string[];
	    flags: string;
	    vlanId: number;
	
	    static createFrom(source: any = {}) {
	        return new InterfaceDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.up = source["up"];
	        this.loopback = source["loopback"];
	        this.mtu = source["mtu"];
	        this.mac = source["mac"];
	        this.ipv4 = source["ipv4"];
	        this.ipv6 = source["ipv6"];
	        this.flags = source["flags"];
	        this.vlanId = source["vlanId"];
	    }
	}
	export class ListeningPort {
	    protocol: string;
	    localAddr: string;
	    port: number;
	    process: string;
	
	    static createFrom(source: any = {}) {
	        return new ListeningPort(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.protocol = source["protocol"];
	        this.localAddr = source["localAddr"];
	        this.port = source["port"];
	        this.process = source["process"];
	    }
	}
	export class LocalVLANInterface {
	    name: string;
	    vlanId: number;
	    parent: string;
	    ips: string[];
	    mac: string;
	    mtu: number;
	    up: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LocalVLANInterface(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.vlanId = source["vlanId"];
	        this.parent = source["parent"];
	        this.ips = source["ips"];
	        this.mac = source["mac"];
	        this.mtu = source["mtu"];
	        this.up = source["up"];
	    }
	}
	export class MTUStep {
	    payloadSize: number;
	    mtuSize: number;
	    success: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MTUStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.payloadSize = source["payloadSize"];
	        this.mtuSize = source["mtuSize"];
	        this.success = source["success"];
	    }
	}
	export class MTUResult {
	    target: string;
	    maxPayload: number;
	    optimalMtu: number;
	    steps: MTUStep[];
	    recommendation: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new MTUResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.target = source["target"];
	        this.maxPayload = source["maxPayload"];
	        this.optimalMtu = source["optimalMtu"];
	        this.steps = this.convertValues(source["steps"], MTUStep);
	        this.recommendation = source["recommendation"];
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
	
	export class RouteEntry {
	    destination: string;
	    gateway: string;
	    interface: string;
	    metric: string;
	    raw: string;
	
	    static createFrom(source: any = {}) {
	        return new RouteEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.destination = source["destination"];
	        this.gateway = source["gateway"];
	        this.interface = source["interface"];
	        this.metric = source["metric"];
	        this.raw = source["raw"];
	    }
	}
	export class SpeedTestResult {
	    url: string;
	    bytes: number;
	    elapsedMs: number;
	    mbps: number;
	    ttfbMs: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new SpeedTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.bytes = source["bytes"];
	        this.elapsedMs = source["elapsedMs"];
	        this.mbps = source["mbps"];
	        this.ttfbMs = source["ttfbMs"];
	        this.error = source["error"];
	    }
	}
	export class SubnetInfo {
	    cidr: string;
	    inputIp: string;
	    network: string;
	    broadcast: string;
	    firstUsable: string;
	    lastUsable: string;
	    subnetMask: string;
	    wildcardMask: string;
	    prefix: number;
	    totalIps: number;
	    usableHosts: number;
	    class: string;
	    isPrivate: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SubnetInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cidr = source["cidr"];
	        this.inputIp = source["inputIp"];
	        this.network = source["network"];
	        this.broadcast = source["broadcast"];
	        this.firstUsable = source["firstUsable"];
	        this.lastUsable = source["lastUsable"];
	        this.subnetMask = source["subnetMask"];
	        this.wildcardMask = source["wildcardMask"];
	        this.prefix = source["prefix"];
	        this.totalIps = source["totalIps"];
	        this.usableHosts = source["usableHosts"];
	        this.class = source["class"];
	        this.isPrivate = source["isPrivate"];
	    }
	}
	export class VLANReachability {
	    profileId: string;
	    vlanId: number;
	    name: string;
	    cidr: string;
	    gateway: string;
	    reachable: boolean;
	    rttMs: number;
	    sameL2: boolean;
	    status: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new VLANReachability(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.vlanId = source["vlanId"];
	        this.name = source["name"];
	        this.cidr = source["cidr"];
	        this.gateway = source["gateway"];
	        this.reachable = source["reachable"];
	        this.rttMs = source["rttMs"];
	        this.sameL2 = source["sameL2"];
	        this.status = source["status"];
	        this.note = source["note"];
	    }
	}

}

export namespace wan {
	
	export class DNSResult {
	    domain: string;
	    recordType: string;
	    server: string;
	    elapsedMs: number;
	    records: string[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new DNSResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domain = source["domain"];
	        this.recordType = source["recordType"];
	        this.server = source["server"];
	        this.elapsedMs = source["elapsedMs"];
	        this.records = source["records"];
	        this.error = source["error"];
	    }
	}
	export class HealthStep {
	    name: string;
	    target: string;
	    ok: boolean;
	    rttMs: number;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new HealthStep(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.target = source["target"];
	        this.ok = source["ok"];
	        this.rttMs = source["rttMs"];
	        this.detail = source["detail"];
	    }
	}
	export class HealthCheckResult {
	    status: string;
	    summary: string;
	    steps: HealthStep[];
	    checkedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new HealthCheckResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.summary = source["summary"];
	        this.steps = this.convertValues(source["steps"], HealthStep);
	        this.checkedAt = source["checkedAt"];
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
	
	export class Heartbeat {
	    online: boolean;
	    target: string;
	    rttMs: number;
	    checkedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new Heartbeat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.online = source["online"];
	        this.target = source["target"];
	        this.rttMs = source["rttMs"];
	        this.checkedAt = source["checkedAt"];
	    }
	}
	export class ProbeResult {
	    target: string;
	    port: number;
	    scheme: string;
	    reachable: boolean;
	    tcpMs: number;
	    httpStatus?: number;
	    ttfbMs?: number;
	    httpTitle?: string;
	    tlsCn?: string;
	    tlsExpiresAt?: number;
	    tlsExpiring?: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ProbeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.target = source["target"];
	        this.port = source["port"];
	        this.scheme = source["scheme"];
	        this.reachable = source["reachable"];
	        this.tcpMs = source["tcpMs"];
	        this.httpStatus = source["httpStatus"];
	        this.ttfbMs = source["ttfbMs"];
	        this.httpTitle = source["httpTitle"];
	        this.tlsCn = source["tlsCn"];
	        this.tlsExpiresAt = source["tlsExpiresAt"];
	        this.tlsExpiring = source["tlsExpiring"];
	        this.error = source["error"];
	    }
	}
	export class PublicIPInfo {
	    ip: string;
	    isp: string;
	    country: string;
	    city: string;
	    asn: string;
	    checkedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new PublicIPInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.isp = source["isp"];
	        this.country = source["country"];
	        this.city = source["city"];
	        this.asn = source["asn"];
	        this.checkedAt = source["checkedAt"];
	    }
	}
	export class TracerouteHop {
	    hop: number;
	    ip: string;
	    hostname: string;
	    rttMs: number;
	    timeout: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TracerouteHop(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hop = source["hop"];
	        this.ip = source["ip"];
	        this.hostname = source["hostname"];
	        this.rttMs = source["rttMs"];
	        this.timeout = source["timeout"];
	    }
	}

}

