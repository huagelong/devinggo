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
  title: 'DevingGo 开发手册', tagline: '后台项目二次开发教程',
  url: 'https://devinggo.devinghub.com', baseUrl: '/', trailingSlash: true,
  favicon: 'img/logo.svg', onBrokenLinks: 'throw',
  i18n: { defaultLocale: 'zh-Hans', locales: ['zh-Hans'] },
  presets: [['classic', { docs: { routeBasePath: '/', sidebarPath: require.resolve('./sidebars.js') }, blog: false, theme: { customCss: require.resolve('./src/css/custom.css') } }]],
  themeConfig: {
    navbar: { title: 'DevingGo', logo: { alt: '', src: 'img/logo.svg' }, items: [{type:'doc',docId:'intro',label:'开发手册',position:'left'}, {href:'https://github.com/huagelong/devinggo',label:'项目源码',position:'right'}] },
    colorMode: { respectPrefersColorScheme: true },
    prism: { theme: prismTheme, additionalLanguages: ['powershell','sql','go','bash'] },
  },
};
