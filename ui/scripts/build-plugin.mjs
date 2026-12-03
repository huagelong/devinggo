import { writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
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
await writeFile(output, `<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>${css.replace(/<\/style/gi,'<\\/style')}</style><div id="app"></div><script>${code}</script>`);
