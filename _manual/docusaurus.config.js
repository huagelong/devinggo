module.exports = {
  title: 'DevingGo 开发手册', tagline: '后台项目二次开发教程',
  url: 'https://huagelong.github.io', baseUrl: '/devinggo/', trailingSlash: true,
  favicon: 'img/logo.svg', onBrokenLinks: 'throw',
  i18n: { defaultLocale: 'zh-Hans', locales: ['zh-Hans'] },
  presets: [['classic', { docs: { routeBasePath: '/', sidebarPath: require.resolve('./sidebars.js') }, blog: false, theme: { customCss: require.resolve('./src/css/custom.css') } }]],
  themeConfig: {
    navbar: { title: 'DevingGo', logo: { alt: '', src: 'img/logo.svg' }, items: [{type:'doc',docId:'intro',label:'开发手册',position:'left'}, {href:'https://github.com/huagelong/devinggo/tree/dev',label:'项目源码',position:'right'}] },
    colorMode: { respectPrefersColorScheme: true },
    prism: { additionalLanguages: ['powershell','sql','go','bash'] },
  },
};
