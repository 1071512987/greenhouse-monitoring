import { useEffect, useState } from 'react'
import { Line, LineChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { CloudSun, Droplets, Gauge, Thermometer } from 'lucide-react'
import { api } from '../lib/api'
import type { DashboardData } from '../types'
import { MetricTile } from '../components/MetricTile'
import './dashboard.css'
const cards=[['indoor-air','temperature_1','空气温度',Thermometer],['indoor-air','humidity_1','空气湿度',Droplets],['indoor-co2','co2_1','二氧化碳',Gauge],['indoor-light','light_1','光照强度',CloudSun]] as const
const stamp=(v:string)=>v?v.slice(5,16):'暂无上报'
const statusLabel={online:'在线',stale:'数据过期',missing:'暂无数据'}
export function DashboardPage(){
 const [device,setDevice]=useState('indoor-air'),[metric,setMetric]=useState('')
 const [data,setData]=useState<DashboardData>(),[error,setError]=useState('')
 useEffect(()=>{
  let active=true,timer=0
  const load=async()=>{try{const d=await api.dashboard(device);if(active){setData(d);setError('')}}catch(e){if(active)setError(e instanceof Error?e.message:'读取失败')}finally{if(active)timer=window.setTimeout(load,10000)}}
  void load();return()=>{active=false;clearTimeout(timer)}
 },[device])
 if(!data)return <div className="state-panel" role="status">{error||'正在读取传感器数据…'}</div>
 const selected=data.devices.find(d=>d.id===device),chosen=selected?.metrics.find(m=>m.metric===metric)??selected?.metrics[0]
 const points=data.selected===device?data.history.map(p=>({time:p.timestamp,value:p.metrics.find(m=>m.metric===chosen?.metric)?.value??null})):[]
 const online=data.devices.filter(d=>d.status==='online').length,attention=data.devices.filter(d=>d.status!=='online')
 return <div className="live-dashboard">
 {error&&<p className="live-warning" role="alert">刷新失败：{error}。保留上次成功读取的数据。</p>}
 <div className="metrics-grid">{cards.map(([id,key,title,icon])=>{
 const d=data.devices.find(d=>d.id===id),m=d?.metrics.find(m=>m.metric===key)
 const age=m?Date.parse(data.checkedAt)-Date.parse(m.recordedAt.replace(' ','T')+'+08:00'):NaN
 return <MetricTile key={key} label={title} value={m?Number(m.value.toFixed(1)):'—'} unit={m?.unit||''} icon={icon} tone="#09803a" note={m?'新普惠 · '+stamp(m.recordedAt)+(age>=0&&age<=600000?'':' · 已过期'):'新普惠 · 温室内 · 暂无数据'}/>
 })}</div>
 <div className="live-upper"><article className="panel">
 <div className="panel__heading"><h2>近 24 小时实测趋势</h2></div>
 <div className="live-selectors"><select aria-label="趋势设备" value={device} onChange={e=>{setDevice(e.target.value);setMetric('')}}>{data.devices.map(d=><option key={d.id} value={d.id}>{d.vendor} · {d.zone} · {d.name}</option>)}</select>
 <select aria-label="趋势指标" value={chosen?.metric??''} onChange={e=>setMetric(e.target.value)} disabled={!chosen}>{!chosen&&<option value="">暂无指标</option>}{selected?.metrics.map(m=><option key={m.metric} value={m.metric}>{m.label}（{m.unit}）</option>)}</select></div>
 <div className="live-chart">{points.some(p=>p.value!==null)?<ResponsiveContainer width="100%" height="100%"><LineChart data={points} margin={{left:4,right:24,top:8,bottom:0}}>
 <CartesianGrid stroke="#dce6df" strokeDasharray="3 4" vertical={false}/><XAxis dataKey="time" tickFormatter={v=>new Date(v).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',timeZone:'Asia/Shanghai'})} minTickGap={40} tick={{fontSize:12}}/>
 <YAxis domain={['auto','auto']} tick={{fontSize:12}} width={60}/><Tooltip labelFormatter={v=>new Date(String(v)).toLocaleString('zh-CN',{timeZone:'Asia/Shanghai'})}/>
 <Line dataKey="value" name={chosen?.label} unit={chosen?.unit} type="linear" stroke="#09803a" strokeWidth={2} dot={false} connectNulls={false}/>
 </LineChart></ResponsiveContainer>:<div className="state-panel">该测点近 24 小时暂无记录</div>}</div>
 <p className="live-caption">5 分钟均值 · 缺测保留断点 · 北京时间 · {chosen?.unit}</p></article>
 <article className="panel"><div className="panel__heading"><h2>采集状态</h2><Gauge size={20}/></div>
 <div className="health-score"><strong>{online}<span className="live-total"> / {data.devices.length}</span></strong><p>逻辑设备在线 · 最近 10 分钟有上报</p></div>
 {['新普惠','华创科技'].map(v=>{const ds=data.devices.filter(d=>d.vendor===v);return <div className="live-source" key={v}><span>{v} · {v==='新普惠'?'HTTP':'MQTT'}</span><b>{ds.filter(d=>d.status==='online').length} / {ds.length}</b></div>})}
 <p className="live-caption">最近设备上报：{stamp(data.devices.map(d=>d.updatedAt).sort().at(-1)??'')}</p><p className="live-caption">看板每 10 秒刷新；采集周期约 2 分钟。</p></article></div>
 <div className="live-lower"><article className="panel"><div className="panel__heading"><h2>设备与测点</h2></div><div className="live-devices">{data.devices.map(d=><button key={d.id} onClick={()=>{setDevice(d.id);setMetric('')}} aria-pressed={device===d.id}><span><b>{d.name}</b><small>{d.vendor} · {d.zone}</small></span><span>{d.metrics.length} 项指标</span><span className={d.status==='online'?'live-online':'live-stale'}>{statusLabel[d.status]}</span></button>)}</div></article>
 <article className="panel"><div className="panel__heading"><h2>数据提醒</h2><span>{attention.length}</span></div><div className="live-attention">{attention.length?attention.map(d=><div key={d.id}><b>{d.vendor} · {d.name}</b><p>{d.status==='missing'?'尚未收到测量记录':'超过 10 分钟未更新，请核查设备或采集链路。'}</p><small>最近上报：{stamp(d.updatedAt)}</small></div>):<p>全部设备近期有数据上报。</p>}</div></article></div>
 </div>
}
