export interface CrudField {
  key: string;
  label: string;
  searchable?: boolean;
  required?: boolean;
}
export interface CrudSchema { fields: CrudField[]; customAction?: string }

export function splitPluginPage(html: string) {
  const prefix = '<!--devinggo-crud-v1:';
  if (!html.startsWith(prefix)) return { html, schema: undefined };
  const end = html.indexOf('-->', prefix.length);
  if (end < 0 || end > 24_000) throw new Error('插件页面声明无效');
  const bytes = Uint8Array.from(atob(html.slice(prefix.length, end)), char => char.charCodeAt(0));
  const schema: CrudSchema = JSON.parse(new TextDecoder().decode(bytes));
  if (!Array.isArray(schema?.fields) || !schema.fields.length || schema.fields.length > 32) throw new Error('插件字段无效');
  const keys = new Set(['id','op','action','constructor','prototype','toString']);
  for (const field of schema.fields) {
    if (!field || typeof field.key !== 'string' || !/^[a-z][a-zA-Z0-9_]{0,39}$/.test(field.key) || keys.has(field.key) || field.key in Object.prototype || typeof field.label !== 'string' || !field.label.trim()) throw new Error('插件字段无效');
    if ([field.searchable, field.required].some(value => value !== undefined && typeof value !== 'boolean')) throw new Error('插件字段选项必须是布尔值');
    keys.add(field.key);
  }
  if (schema.customAction !== undefined && typeof schema.customAction !== 'string') throw new Error('插件操作名称无效');
  return { html: html.slice(end+3), schema };
}
