const { themes } = require('prism-react-renderer');

const prismTheme = {
  ...themes.palenight,
  styles: [
    ...themes.palenight.styles,
    { types: ['comment'], style: { color: '#a4acc4' } },
    { types: ['boolean'], style: { color: '#ff7891' } },
  ],
};

module.exports = {
  title: 'DevingGo', tagline: '面向 AI 编程的 Go 后台开发框架',
  url: 'https://devinggo.devinghub.com', baseUrl: '/', trailingSlash: true,
  favicon: 'img/logo.svg', onBrokenLinks: 'throw',
  i18n: { defaultLocale: 'zh-Hans', locales: ['zh-Hans'] },
  clientModules: [require.resolve('./src/searchNavigation.js')],
  themes: [['@easyops-cn/docusaurus-search-local', {
    hashed: true, language: ['zh', 'en'], indexBlog: false, highlightSearchTermsOnTargetPage: true,
  }]],
  plugins: [['@docusaurus/plugin-client-redirects', {
    // 仅为改版前已发布的章节保留根路径。
    redirects: [
      'architecture', 'cache', 'cron', 'deployment', 'frontend', 'generate',
      'lifecycle', 'make', 'notice', 'permissions', 'plugins', 'realtime',
      'reference', 'schema', 'setup', 'worker',
    ].map(id => ({from: '/' + id + '/', to: '/docs/' + id + '/'})),
  }]],
  presets: [['classic', { docs: { routeBasePath: 'docs', sidebarPath: require.resolve('./sidebars.js') }, blog: false, theme: { customCss: require.resolve('./src/css/custom.css') } }]],
  themeConfig: {
    navbar: { title: 'DevingGo', logo: { alt: '', src: 'img/logo.svg' }, items: [{to:'/',exact:true,label:'首页',position:'left'}, {to:'/docs/',label:'开发手册',position:'left'}, {href:'https://github.com/huagelong/devinggo',label:'GitHub',position:'right'}] },
    colorMode: { respectPrefersColorScheme: true },
    prism: { theme: prismTheme, additionalLanguages: ['powershell','sql','go','bash'] },
  },
};
