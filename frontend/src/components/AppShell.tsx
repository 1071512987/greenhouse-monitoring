import type { ReactNode } from 'react'
import { getAgentDefinition } from '../lib/agentCatalog'
import { sensorCategories } from '../lib/sensorCatalog'
import type { AgentId, SensorCategoryId } from '../types'
import logo from '../assets/branding/huanong-agent-logo.webp'
import wordmark from '../assets/branding/huanong-zhikong-wordmark.png'
import university from '../assets/branding/hzau-logo-white.png'

export type PageId = 'home' | 'plaza' | 'dashboard' | 'sensors' | 'agent'
type Navigation = { page: PageId; onNavigate: (page: PageId) => void }
const sections = [['home','智能问答'], ['plaza','智能体广场'], ['dashboard','温室监控'], ['sensors','传感器']] as const

export function PortalHeader({ page, onNavigate }: Navigation) {
  const active = page === 'agent' ? 'plaza' : page
  return <header className="portal-header">
    <button className="portal-brand" onClick={() => onNavigate('home')} aria-label="华农智控首页"><img src={logo} alt="" /><img className="portal-wordmark" src={wordmark} alt="华农·智控" /></button>
    <nav aria-label="平台导航">{sections.map(([id, label]) => <button key={id} className={active === id ? 'selected' : ''} aria-current={active === id ? 'location' : undefined} onClick={() => onNavigate(id)}>{label}</button>)}</nav>
    <img className="portal-university" src={university} alt="华中农业大学" />
  </header>
}

export function AppShell({ page, sensorCategory, agentId, onNavigate, onSensorCategoryChange, children }: Navigation & {
  sensorCategory: SensorCategoryId; agentId: AgentId
  onSensorCategoryChange: (id: SensorCategoryId) => void; children: ReactNode
}) {
  return <div className="module-shell">
    <PortalHeader page={page} onNavigate={onNavigate} />
    <main className="module-main">
      <div className="module-toolbar">
        <h1>{page === 'dashboard' ? '环境总览' : page === 'sensors' ? '传感器' : <><button onClick={() => onNavigate('plaza')}>智能体广场</button><span aria-hidden="true"> › </span>{getAgentDefinition(agentId).label}</>}</h1>
        {page === 'sensors' && <select aria-label="设备分类" value={sensorCategory} onChange={event => onSensorCategoryChange(event.target.value as SensorCategoryId)}>
          {sensorCategories.map(c => <option key={c.id} value={c.id}>{c.label}</option>)}
        </select>}
      </div>
      <section className="workspace__content">{children}</section>
    </main>
  </div>
}
