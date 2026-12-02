import { defineOverridesPreferences } from '@vben/preferences';

/**
 * @description DevingGo 管理控制台偏好配置（企业工作台 · 主操作蓝 #006BE6 体系）
 */
export const overridesPreferences = defineOverridesPreferences({
  app: {
    name: (() => {
      const title = import.meta.env.VITE_APP_TITLE?.trim();
      if (!title || title.toLowerCase() === 'devinggo') return 'DevingGo';
      return title;
    })(),
    accessMode: 'mixed',
    defaultAvatar: '/avatar-default.svg',
    defaultHomePath: '/analytics',
    enablePreferences: import.meta.env.VITE_SHOW_PREFERENCES_BUTTON !== 'false',
    enableStickyPreferencesNavigationBar: false,
    layout: 'mixed-nav',
    watermark: false,
  },
  sidebar: {
    collapsed: false,
    width: 224,
  },
  navigation: {
    accordion: true,
    styleType: 'rounded',
  },
  tabbar: {
    height: 38,
    middleClickToClose: true,
    showMaximize: false,
    showRefresh: false,
    styleType: 'chrome',
  },
  breadcrumb: {
    showHome: true,
  },
  copyright: {
    companyName: 'DevingGo',
    companySiteLink: '',
    date: '2026',
    enable: true,
    icp: '',
    icpLink: '',
  },
  footer: {
    enable: false,
  },
  logo: {
    source: '/logo.svg',
  },
  theme: {
    builtinType: 'custom',
    colorDestructive: 'hsl(0 90% 60%)',
    colorPrimary: 'hsl(212 100% 45%)',
    colorSuccess: 'hsl(134 100% 35%)',
    colorWarning: 'hsl(29 100% 50%)',
    fontSize: 16,
    mode: 'light',
    radius: '0.5',
    semiDarkHeader: true,
    semiDarkSidebar: true,
    semiDarkSidebarSub: true,
  },
  transition: {
    enable: true,
    loading: false,
    name: 'fade',
    progress: true,
  },
  widget: {
    fullscreen: false,
    refresh: false,
    timezone: false,
  },
});
