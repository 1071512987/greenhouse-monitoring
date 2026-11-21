import type { ReactNode } from 'react'
import { getAgentDefinition } from '../lib/agentCatalog'
import { sensorVendors, sensorNavItems } from '../lib/sensorCatalog'
import type { AgentId, SensorVendorId } from '../types'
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

export function AppShell({ page, sensorVendor, sensorId, agentId, onNavigate, onSelectSensor, children }: Navigation & {
  sensorVendor: SensorVendorId; sensorId: string; agentId: AgentId
  onSelectSensor: (vendor: SensorVendorId, id: string) => void; children: ReactNode
}) {
  return <div className="module-shell">
    <PortalHeader page={page} onNavigate={onNavigate} />
    <main className="module-main">
      <div className="module-toolbar">
        <h1>{page === 'dashboard' ? '环境总览' : page === 'sensors' ? '传感器' : <><button onClick={() => onNavigate('plaza')}>智能体广场</button><span aria-hidden="true"> › </span>{getAgentDefinition(agentId).label}</>}</h1>
        {page === 'sensors' && <><select aria-label="设备来源" value={sensorVendor} onChange={e => onSelectSensor(e.target.value as SensorVendorId, 'all')}>{sensorVendors.map(v => <option key={v.id} value={v.id}>{v.label}</option>)}</select><select aria-label="设备分类" value={sensorId} onChange={e => onSelectSensor(sensorVendor,e.target.value)}><option value="all">全部设备</option>{sensorNavItems.filter(v=>v.vendorId===sensorVendor).map(v=><option key={v.id} value={v.id}>{v.label}</option>)}</select></>}
      </div>
      <section className="workspace__content">{children}</section>
    </main>
  </div>
}
