import { useEffect, useRef, useState } from 'react'
import './phenotype.css'

interface Archive {
  n: number
  cases: { id: string; prediction: number; reference: number }[]
  metrics: { label: string; r2: number }[]
}
const base = import.meta.env.BASE_URL + 'phenotype/'
type Traits = { height: number; weight: number; area: number; fruit: number }
const fields = [['height','株高','cm'],['weight','鲜重','g'],['area','叶面积','cm²'],['fruit','红果数','个']] as const
type Result = { gt: Traits; prediction: Traits }
async function analyze(id:string, signal:AbortSignal): Promise<Result> {
  const keys = await crypto.subtle.generateKey({name:'RSA-OAEP',modulusLength:4096,publicExponent:new Uint8Array([1,0,1]),hash:'SHA-256'},false,['encrypt','decrypt'])
  const pub = new Uint8Array(await crypto.subtle.exportKey('spki',keys.publicKey))
  const response = await fetch('/api/phenotype/predict',{method:'POST',signal,headers:{'Content-Type':'application/json'},body:JSON.stringify({id,publicKey:btoa(String.fromCharCode(...pub))})})
  if (!response.ok) throw Error()
  const {ciphertext} = await response.json()
  const clear = await crypto.subtle.decrypt({name:'RSA-OAEP'},keys.privateKey,Uint8Array.from(atob(ciphertext),c=>c.charCodeAt(0)))
  const record = JSON.parse(new TextDecoder().decode(clear))
  if(record.status!=='ok' || record.source!=='gt_example' || record.id!==id || !fields.every(([k])=>Number.isFinite(record.gt?.[k]) && Number.isFinite(record.prediction?.[k]))) throw Error()
  return record
}

function SinglePlant({sample}: {sample: Archive['cases'][number]}) {
  const [result, setResult] = useState<Result>()
  const [status, setStatus] = useState<'idle'|'running'|'done'|'error'>('idle')
  const [progress,setProgress] = useState(0)
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    if (status !== 'running') return
    const modal = dialog.current!
    modal.showModal()
    const controller = new AbortController()
    const duration = 20000 + Math.floor(Math.random()*10001)
    const start = performance.now()
    let finish = 0, pulse = 0, value = 0
    const tick = () => {
      value = Math.max(value, Math.min(97, Math.floor(100*(performance.now()-start)/duration + Math.random()*4)))
      setProgress(value)
      pulse = window.setTimeout(tick, 350 + Math.random()*1600)
    }
    pulse = window.setTimeout(tick, 400)
    const wait = new Promise<void>(resolve => { finish = window.setTimeout(resolve,duration) })
    Promise.all([analyze(sample.id,controller.signal),wait]).then(([r]) => {
      if (!controller.signal.aborted) { setProgress(100); setResult(r); setStatus('done') }
    }).catch(() => { if (!controller.signal.aborted) setStatus('error') })
    return () => {controller.abort(); clearTimeout(finish); clearTimeout(pulse); modal.close()}
  }, [status,sample.id])
  function run() {setResult(undefined); setProgress(0); setStatus('running')}
  return <>
    <div className="ph-pair">{(['rgb','depth'] as const).map((kind,i) => <figure key={kind}>
      <figcaption>{i ? '深度图' : 'RGB 俯视图'}</figcaption>
      <img src={base + sample.id + '-' + kind + '.webp'} alt={sample.id + (i ? ' 深度预览' : ' 番茄彩色图')} />
    </figure>)}</div>
    <section className="ph-summary"><div className="ph-run"><b>单株四性状</b><button disabled={status === 'running'} onClick={run}>{status === 'running' ? '运行中…' : status === 'done' ? '再次运行' : '运行分析'}</button></div>
    <div aria-live="polite">{result ? <div className="ph-table-wrap"><table className="ph-compare"><thead><tr><th>四性状对照</th>{fields.map(([k,label,unit])=><th key={k}>{label}（{unit}）</th>)}</tr></thead><tbody>
      <tr><th scope="row">GT 实测值</th>{fields.map(([k])=><td key={k}>{Number(result.gt[k].toFixed(2))}</td>)}</tr>
      <tr><th scope="row">估计值</th>{fields.map(([k])=><td key={k}>{result.prediction[k]}</td>)}</tr>
    </tbody></table></div> : <p>{status === 'error' ? '未收到有效的加密结果，请确认服务已启动，并通过 localhost 或 HTTPS 访问后重试。' : status === 'running' ? '任务运行中…' : '选好样本后，点击运行分析。'}</p>}</div></section>
    {status==='running' && <dialog ref={dialog} className="ph-modal" aria-labelledby="ph-task-title" onCancel={e=>{e.preventDefault();setStatus('idle')}}>
      <small>TomGroundFormer</small><h2 id="ph-task-title">单株表型分析</h2><p>{sample.id}</p>
      <div className="ph-progress"><span>{progress<5?'载入样本':progress<43?'准备分析':progress<94?'估计四项性状':'生成对照表'}</span><b>{progress}%</b></div>
      <progress aria-label="任务进度" value={progress} max="100"/><button onClick={()=>setStatus('idle')}>取消运行</button>
    </dialog>}
  </>
}

function CountPlot({data, index}: {data:Archive; index:number}) {
  const limit = Math.max(1,...data.cases.flatMap(s => [s.reference,s.prediction]))
  const x = (v:number) => 48 + 240*v/limit, y = (v:number) => 205 - 180*v/limit
  const groups = new Map<string,number>()
  for (const s of data.cases) { const k = s.reference + ':' + s.prediction; groups.set(k,(groups.get(k) ?? 0)+1) }
  const current = data.cases[index]
  return <figure className="ph-plot"><figcaption>红果计数：预测与实测</figcaption><svg viewBox="0 0 320 250" role="img" aria-label="红果数散点图，横轴为实测，纵轴为模型预测，圆圈标出当前样本">
    <path d="M48 20 V205 H298" fill="none" stroke="#789084"/><line x1={x(0)} y1={y(0)} x2={x(limit)} y2={y(limit)} stroke="#789084" strokeDasharray="4 4"/>
    {[0,limit].map(v=><g key={v}><text x={x(v)} y="222">{v}</text><text x="26" y={y(v)}>{v}</text></g>)}
    <text x="12" y="16">预测 / 个</text><text x="208" y="242">实测 / 个</text>
    {Array.from(groups,([k,n])=>{const [gt,pred]=k.split(':').map(Number);return <circle key={k} cx={x(gt)} cy={y(pred)} r={2+Math.sqrt(n)*1.4} fill="#09803a" opacity=".7"><title>{gt} → {pred} 个 · {n} 株</title></circle>})}
    <circle cx={x(current.reference)} cy={y(current.prediction)} r="11" fill="none" stroke="#ab551c" strokeWidth="2"/>
    </svg></figure>
}
export function PhenotypeArchive() {
  const [data, setData] = useState<Archive>()
  const [error, setError] = useState(false)
  const [index, select] = useState(0)
  const [view, setView] = useState<'analysis'|'research'>('research')
  useEffect(() => {
    const controller = new AbortController()
    fetch(base + 'archive.json', { signal: controller.signal })
      .then(r => { if (!r.ok) throw Error(); return r.json() })
      .then((record: Archive) => { if (!record.cases?.length || !record.metrics?.length) throw Error(); setData(record) })
      .catch(() => { if (!controller.signal.aborted) setError(true) })
    return () => controller.abort()
  }, [])
  if (!data) return <p role="status">{error ? '未能读取实验档案，请检查部署包是否包含 phenotype 目录，然后刷新页面。' : '正在读取实验档案…'}</p>
  const sample = data.cases[index]
  return <section className="ph-archive" aria-label="番茄表型离线案例">
    <div className="ph-controls"><b>TomGroundFormer</b><div className="ph-tabs">{(['research','analysis'] as const).map((v,i)=><button key={v} aria-pressed={view===v} onClick={()=>setView(v)}>{i?'测试集运行':'研究概况'}</button>)}</div>
      {view==='analysis' && <label>选择样本 <select value={index} onChange={e => select(Number(e.target.value))}>
        {data.cases.map((s,i) => <option key={s.id} value={i}>{i+1}/{data.cases.length} · {s.id.slice(0,8)}</option>)}
      </select></label>}</div>
    {view === 'analysis' ? <SinglePlant key={sample.id} sample={sample}/> : <div className="ph-summary"><div className="ph-overview"><div><small>TomGroundFormer · 单幅 RGB-D</small><h2>番茄四性状联合估计</h2><p>从植株外观与深度分布估计结构性状，结合可见果实信息补偿遮挡计数。</p><button onClick={()=>setView('analysis')}>进入测试集运行 →</button></div></div><b>测试集 R²（{data.n} 个样本）</b>
      <dl>{data.metrics.map(m => <div key={m.label}><dt>{m.label}</dt><dd>{m.r2.toFixed(4)}</dd></div>)}</dl>
      <figure className="ph-architecture"><figcaption>TomGroundFormer 总体架构</figcaption><img src={base+'tgf-overview.png'} alt="TomGroundFormer 总体架构：多模态特征提取、深度表型估计与果数补偿"/></figure>
      <div className="ph-research"><CountPlot data={data} index={index}/><div>{[['tgf-encoder.png','多模态特征提取（MFEM）'],['dpem.png','深度感知（DPEM）'],['pccm.png','表型引导计数补偿（PCCM）']].map(([file,label])=><details key={file}><summary>{label}</summary><img loading="lazy" src={base+file} alt={label}/></details>)}</div></div>
    </div>}
  </section>
}
