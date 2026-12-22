import React, {useState} from 'react';
import Layout from '@theme/Layout';
import Link from '@docusaurus/Link';
import CodeBlock from '@theme/CodeBlock';
import styles from './index.module.css';

const screens = [
  ['workspace', '数据概览'], ['menu', '菜单管理'], ['roles', '角色权限'], ['plugins', '插件安装'],
];
const features = [
  ['intro', 'AI 辅助开发', '把业务需求写成具体任务，按手册里的检查步骤验收 AI 生成的改动。'],
  ['generate', '代码生成', '从数据表生成 Go 接口和 Vue 管理页，写入前先预览文件清单。'],
  ['setup', '多数据库', '用 SQLite 在本机体验，也可以连接 PostgreSQL 或 MySQL 开发。'],
  ['permissions', '角色权限', '为不同角色分配菜单和操作权限，再用实际请求验证接口访问范围。'],
  ['plugins', '插件管理', '从后台安装插件包，管理插件版本和启用状态。'],
  ['cron', '定时任务', '配置执行周期，核对执行记录，定位任务没有按时运行的原因。'],
];
const steps = [['schema', '创建业务表'], ['generate', '生成接口和页面'], ['permissions', '分配权限'], ['frontend', '验证管理页']];
const repo = 'https://github.com/huagelong/devinggo';

function Preview() {
  const [selected, select] = useState(0);
  const [id, label] = screens[selected];
  return <section className={styles.preview} aria-label="后台功能预览">
    <div className={styles.tabs}>
      {screens.map(([key, title], i) => <button key={key} aria-pressed={selected === i}
        onClick={() => select(i)}>{title}</button>)}
    </div>
    <a href={`/img/${id}.png`} target="_blank" rel="noopener noreferrer" aria-label={`查看${label}大图`}>
      <img src={`/img/${id}.png`} width="1440" height="900" alt={`DevingGo ${label}界面`} />
    </a>
  </section>;
}

export default function Home() {
  return <Layout title="面向 AI 编程的 Go 后台开发框架" description="DevingGo 基于 GoFrame 和 Vue 3，提供代码生成、权限管理、任务调度和插件管理。查看后台演示，从 SQLite 快速开始。">
    <main className={styles.home}>
      <div className={styles.stage}>
        <header className={styles.hero}>
          <h1>面向 AI 编程的<br/><span>Go 后台开发框架</span></h1>
          <p>DevingGo 基于 GoFrame 和 Vue 3，可从业务表生成接口和管理页。<br/>借助内置 AI 技能，完成建表、权限配置和功能验证。</p>
          <div className={styles.actions}>
            <Link to="/docs/quickstart/">快速开始　→</Link>
            <Link href="http://122.152.211.127:8070/">在线演示 ↗</Link>
          </div>
        </header>
        <Preview/>
      </div>
      <section className={styles.section}>
        <h2>为什么选择 DevingGo</h2>
        <div className={styles.features}>
          {features.map(([id, name, text]) => <Link key={id} to={id === 'intro' ? '/docs/' : `/docs/${id}/`}>
            <h3>{name} <span>↗</span></h3><p>{text}</p>
          </Link>)}
        </div>
        <h2>动手做一个文章管理页</h2>
        <ol className={styles.steps}>{steps.map(([id, name], i) =>
          <li key={id}><Link to={`/docs/${id}/`}><span>0{i+1}</span>{name}</Link></li>)}</ol>
        <div className={styles.start}>
          <div><h2>快速开始</h2><p>下载 dev 分支，按教程核对本地 SQLite 配置，再启动后台。</p>
            <Link to="/docs/quickstart/">查看完整步骤 →</Link></div>
          <CodeBlock language="bash">{`git clone -b dev ${repo}.git
cd devinggo
cp manifest/config/config.example.yaml manifest/config/config.yaml
cp hack/config.example.yaml hack/config.yaml`}</CodeBlock>
        </div>
      </section>
      <footer className={styles.footer}><strong>DevingGo</strong><Link to="/docs/">开发手册</Link>
        <Link href={repo + '/issues'}>问题反馈</Link><Link href={repo}>GitHub ↗</Link></footer>
    </main>
  </Layout>;
}
