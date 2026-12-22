const group = (label, items) => ({type: 'category', label, collapsed: false, items});

module.exports = {
  handbook: [
    'intro',
    group('快速入门', ['quickstart', 'setup', 'lifecycle']),
    group('开发指南', ['architecture', 'notice', 'schema', 'generate', 'permissions', 'frontend']),
    group('进阶功能', ['worker', 'cron', 'cache', 'realtime', 'plugins']),
    group('部署与排障', ['deployment', 'reference']),
    'make',
  ],
};
