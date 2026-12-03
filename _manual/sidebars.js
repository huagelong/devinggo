module.exports = {
  handbook: [
    'intro', 'setup',
    {type: 'category', label: '代码生成', link: {type:'doc', id:'generate'}, items: ['schema', 'architecture', 'notice', 'plugins']},
    'permissions', 'frontend',
    {type: 'category', label: '消息队列', link: {type:'doc', id:'worker'}, items: ['cron', 'realtime']},
    'deployment',
    {type: 'category', label: '命令参考', items: ['make', 'reference']},
  ],
};
