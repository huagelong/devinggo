import common from '../../packages/locales/src/langs/zh-CN/common.json';
const messages: Record<string, string> = {'plugin.crud.content':'内容','plugin.crud.search':'请输入内容','plugin.crud.confirmDelete':'确认删除这条记录？'};
export function $t(key: string) {
  return messages[key] ?? (common as Record<string,unknown>)[key.replace(/^common\./,'')] ?? key;
}
