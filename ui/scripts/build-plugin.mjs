import { readFile, writeFile } from 'node:fs/promises';
import { gzipSync } from 'node:zlib';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import vue from '@vitejs/plugin-vue';
import { build } from 'vite';

const [entry, output] = process.argv.slice(2);
const workspace = fileURLToPath(new URL('../', import.meta.url));
const result = await build({
  configFile: false,
  root: workspace,
  publicDir: false,
  plugins: [vue()],
  resolve: { alias: [
    { find: '#/components/icons', replacement: resolve(workspace,'scripts/plugin-crud/icons.ts') },
    { find: '#/components/crud', replacement: resolve(workspace,'apps/backend/src/components/crud') },
    { find: '@plugin/crud.css', replacement: resolve(workspace,'scripts/plugin-crud/crud.css') },
    { find: '@vben/locales', replacement: resolve(workspace,'scripts/plugin-crud/locale.ts') },
    { find: 'tdesign-icons-vue-next', replacement: resolve(workspace,'apps/backend/node_modules/tdesign-icons-vue-next/esm/index.js') },
    { find: /^tdesign-vue-next$/, replacement: resolve(workspace,'apps/backend/node_modules/tdesign-vue-next/es/index.mjs') },
    { find: /^vue$/, replacement: resolve(workspace, 'node_modules/vue/dist/vue.runtime.esm-bundler.js') },
    { find: 'tdesign-vue-next', replacement: resolve(workspace, 'apps/backend/node_modules/tdesign-vue-next') },
  ] },
  define: { 'process.env.NODE_ENV': JSON.stringify('production') },
  build: {
    write: false, minify: true, cssMinify: true,
    lib: { entry: resolve(entry), name: 'PluginPage', formats: ['iife'] },
  },
});
const files = (Array.isArray(result) ? result : [result]).flatMap(bundle => bundle.output);
const scripts = files.filter(file => file.type === 'chunk');
const assets = files.filter(file => file.type === 'asset');
if (scripts.length !== 1 || assets.some(file => !file.fileName.endsWith('.css'))) {
  throw new Error('Plugin pages must bundle into a single script and inline CSS');
}
const css = assets.map(file => String(file.source)).join('\n');
const code = scripts[0].code.replace(/<\/script/gi, '<\\/script');
const html = `<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>${css.replace(/<\/style/gi,'<\\/style')}</style><div id="app"></div><script>${code}</script>`;
let page = html;
if (Buffer.byteLength(html) > 512 * 1024) {
  // Store static component code and styles compressed within the signed page.
  const packed = gzipSync(JSON.stringify([css, scripts[0].code]), {level:9}).toString('base64');
  page = `<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><div id="app"></div><script>(async()=>{const bytes=Uint8Array.from(atob('${packed}'),c=>c.charCodeAt(0));const [css,js]=await new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))).json();const style=document.createElement('style');style.textContent=css;document.head.append(style);const script=document.createElement('script');script.textContent=js;document.body.append(script)})().catch(()=>{document.getElementById('app').textContent='插件页面加载失败'})</script>`;
}

// The signed page carries the host layout declaration and the isolated extension together.
const schemaFile = resolve(dirname(entry), 'crud.json');
let schema;
try {
  schema = await readFile(schemaFile, 'utf8');
} catch (error) {
  if (error.code !== 'ENOENT') throw error;
}
if (schema !== undefined) {
  const declaration = JSON.stringify(JSON.parse(schema));
  page = `<!--devinggo-crud-v1:${Buffer.from(declaration).toString('base64')}-->${page}`;
}
await writeFile(output, page);
