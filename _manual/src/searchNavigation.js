// 路由预加载期间旧导航栏仍在页面上，避免在即将卸载的输入框中启动异步搜索。
export function onRouteUpdate({previousLocation, location}) {
  if (!previousLocation || previousLocation.pathname === location.pathname) return;
  const input = document.querySelector('input.navbar__search-input:enabled');
  if (!input) return;
  input.disabled = true;
  return () => { input.disabled = false; };
}
