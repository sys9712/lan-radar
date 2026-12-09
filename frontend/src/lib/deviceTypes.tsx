import {
  Camera,
  Cpu,
  HardDrive,
  HelpCircle,
  Laptop,
  Monitor,
  Printer,
  Router,
  Server,
  Smartphone,
} from 'lucide-react';
import type { DeviceType, Host } from '../types/lan';

export const DEVICE_TYPE_META: Record<
  DeviceType,
  { label: string; icon: typeof Monitor; short: string }
> = {
  router: { label: '路由器 / 閘道', short: '路由器', icon: Router },
  nas: { label: 'NAS 儲存', short: 'NAS', icon: HardDrive },
  server: { label: '伺服器 / VM', short: '伺服器', icon: Server },
  windows: { label: 'Windows 電腦', short: 'Windows', icon: Monitor },
  mac: { label: 'Mac 電腦', short: 'Mac', icon: Laptop },
  mobile: { label: '手機 / 平板', short: '行動裝置', icon: Smartphone },
  printer: { label: '印表機', short: '印表機', icon: Printer },
  camera: { label: '攝影機 / NVR', short: '攝影機', icon: Camera },
  iot: { label: 'IoT 智慧裝置', short: 'IoT', icon: Cpu },
  unknown: { label: '未分類', short: '未分類', icon: HelpCircle },
};

export const DEVICE_TYPE_OPTIONS: DeviceType[] = [
  'router',
  'nas',
  'server',
  'windows',
  'mac',
  'mobile',
  'printer',
  'camera',
  'iot',
  'unknown',
];

export function getEffectiveDeviceType(host: Host): DeviceType {
  if (host.customDeviceType) return host.customDeviceType;
  return host.deviceType || 'unknown';
}

export function getWebPortUrl(ip: string, port: number): string | null {
  switch (port) {
    case 80:
      return `http://${ip}`;
    case 443:
      return `https://${ip}`;
    case 81:
    case 3000:
    case 5000:
    case 5173:
    case 8000:
    case 8008:
    case 8080:
    case 8081:
    case 8088:
    case 8096:
    case 8123:
    case 8888:
    case 9000:
    case 9090:
      return `http://${ip}:${port}`;
    case 4443:
    case 5001:
    case 6443:
    case 7443:
    case 8006:
    case 8443:
    case 9443:
      return `https://${ip}:${port}`;
    default:
      return null;
  }
}
