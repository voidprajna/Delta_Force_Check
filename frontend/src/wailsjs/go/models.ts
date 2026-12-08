// Cnippet generated automatically. DO NOT EDIT.

// GoType: SystemInfo
export interface SystemInfo {
  os: string;
  architecture: string;
  hostname: string;
  username: string;
  cpu: string;
  cpuCores: number;
  memory: string;
  gpu: string;
}

// GoType: CheckItem
export interface CheckItem {
  id: string;
  name: string;
  category: string;
  status: string;
  detail: string;
  solution: string;
}

// GoType: Summary
export interface Summary {
  total: number;
  pass: number;
  warning: number;
  danger: number;
  info: number;
  score: number;
}

// GoType: CheckResult
export interface CheckResult {
  items: CheckItem[];
  summary: Summary;
  checkedAt: string;
  systemInfo: SystemInfo;
}
