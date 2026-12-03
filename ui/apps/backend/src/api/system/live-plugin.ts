import { requestClient } from '#/api/request';

export interface LiveModule {
  id: string;
  title: string;
  description: string;
  installation: number;
  version: number;
  enabled: boolean;
  upgrade_required: boolean;
}
const base = '/system/livePlugin';
export function listLiveModules() {
  return requestClient.get<{items: LiveModule[]}>(`${base}/list`);
}
export function installLiveModule(file: File) {
  const form = new FormData();
  form.append('file', file);
  return requestClient.post(`${base}/deploy`, form);
}
export function setLiveModuleStatus(id: string, enabled: boolean) {
  return requestClient.post(`${base}/status`, { id, enabled });
}
export function deleteLiveModule({ id, installation, version }: LiveModule) {
  return requestClient.post(`${base}/delete`, { id, installation, version });
}
export function loadLivePage(id: string) {
  return requestClient.get<{html: string; title: string; version: number}>(`${base}/page`, {params: {id}});
}
export function callLiveModule(id: string, version: number, action: 'read' | 'write', input: unknown) {
  return requestClient.post<{result: unknown}>(`${base}/call`, {id, version, action, input});
}
