module.exports = {
  handbook: [
    'intro', 'lifecycle', 'setup',
    {type: 'category', label: '代码生成', link: {type:'doc', id:'generate'}, items: ['schema', 'architecture', 'notice']},
    'permissions', 'frontend',
    'worker',
    'deployment',
    {type: 'category', label: '特色功能', collapsed: false, items: ['cron', 'cache', 'realtime', 'plugins']},
    {type: 'category', label: '命令参考', items: ['make', 'reference']},
  ],
};
