import {useState} from 'react';
import {Switch,Button,Modal,Tag,Alert,Input,Popconfirm,Empty,Space,Spin,theme} from 'antd';
import {DeleteOutlined,AuditOutlined,HistoryOutlined,BranchesOutlined} from '@ant-design/icons';
import { HttpUtil, SizeFormatter } from '@/utils';
import {usePanelDateTime} from '@/hooks/usePanelDateTime';
type Item={Remaining?:number|null;Unlimited?:boolean;At?:number;PID?:number;Version?:string;Exit?:string;Detail?:string;Action?:string;Frames?:string;ID?:number;Email?:string;Reason?:string;Source?:string;Mismatch?:boolean;Until?:number};
const modes={trash:['سطل زباله',DeleteOutlined],accounts:['بررسی کاربران',AuditOutlined],routes:['تداخل مسیرها',BranchesOutlined],incident:['قطعی‌های اخیر',HistoryOutlined]} as const;
async function call<T>(action:string,ID?:number,IDs?:number[]){
 const r=await HttpUtil.post<T>('/panel/api/server/diagnose/'+action,{ID,IDs},{silent:true,headers:{'Content-Type':'application/json'}});
 if(!r.success)throw Error(r.msg||'درخواست ناموفق بود');
 return r.obj;
}
export async function preflight(){
 try{await call('check');return '✓ فایل پیکربندی فعلی با هستهٔ نصب‌شده معتبر است. این آزمون، سازگاری نسخهٔ بعدی پنل را تضمین نمی‌کند.'}
 catch{return '⚠ بررسی فایل فعلی با هسته موفق نشد. پیش از ادامه تنظیمات و وضعیت هسته را بررسی کنید.'}
}
export default function PanelChecks({mode,refresh}:{mode:keyof typeof modes;refresh?:()=>void}){
 const [open,setOpen]=useState(false),[busy,setBusy]=useState(false),[error,setError]=useState(''),[query,setQuery]=useState(''),[rows,setRows]=useState<Item[]>([]);
 const [paused,setPaused]=useState<boolean>(),[result,setResult]=useState('');
 const [title,Icon]=modes[mode];const {token}=theme.useToken();const {formatDateTime}=usePanelDateTime();
 async function load(action?:string,id?:number){
 setBusy(true);setError('');setResult('');
 try{
 if(action==='restoreAll'){
 const r=await call<{Restored:number;Failed:number}>(action,undefined,rows.map(x=>x.ID!));
 if(r)setResult('بازیابی شد: '+r.Restored+' · ناموفق: '+r.Failed);
 refresh?.();
 }else if(action){await call(action,id);refresh?.()}
 if(mode==='trash'){
 const status=await HttpUtil.get<{purgePaused:boolean}>('/panel/api/clients/trash/status',undefined,{silent:true});
 if(!status.success||typeof status.obj?.purgePaused!=='boolean')throw Error('وضعیت حذف خودکار دریافت نشد');
 setPaused(status.obj.purgePaused);
 }
 const data=await call<Item[]|string[]|string>(mode);
 setRows(typeof data==='string'?(data?[{Reason:data}]:[]):(data??[]).map(x=>typeof x==='string'?{Reason:x}:x).sort((a:Item,b:Item)=>Number(!!b.Mismatch)-Number(!!a.Mismatch)))
 }catch(e){setError(String(e))}finally{setBusy(false)}
 }
 const filtered=rows.filter(x=>[x.Email,x.Reason,x.Source].join(' ').toLowerCase().includes(query.toLowerCase()));
 return <><Button size="small" color={mode==='trash'?'red':'blue'} variant="filled" icon={<Icon/>} onClick={()=>{setOpen(true);setQuery('');setRows([]);void load()}}>{title}</Button>
 <Modal open={open} title={title} width={680} footer={null} onCancel={()=>{if(!busy)setOpen(false)}} mask={{closable:!busy}}>
 <div dir="rtl" style={{display:'grid',gridTemplateColumns:'minmax(0,1fr)',gap:10}}>
 <small style={{color:token.colorTextSecondary}}>{{trash:'حذف تکی و گروهی · مهلت بازیابی ۷ روز · اطلاعات اتصال قبلی دوباره معتبر می‌شود.',accounts:'فقط موارد نیازمند بررسی · مقایسهٔ کاربران اینباندهای محلی با هسته؛ آفلاین بودن به‌تنهایی خطا نیست.',routes:'بررسی قوانین ذخیره‌شده با مقصد مشترک؛ ترتیب و شرط‌های دیگر ممکن است عمدی باشند.',incident:'۱۰ توقف غیرمنتظرهٔ اخیر هسته · به وقت تهران'}[mode]}</small>
 {mode==='trash'&&<Space wrap style={{justifyContent:'space-between'}}>
 <Space><Switch aria-label="توقف حذف خودکار" checked={!!paused} disabled={busy||paused===undefined} onChange={v=>void load(v?'trashPause':'trashResume')}/>توقف حذف خودکار</Space>
 <Popconfirm title={'بازیابی همهٔ '+rows.length+' مورد سطل، حتی موارد خارج از جست‌وجو؟'} description="اطلاعات اتصال قبلی بازیابی می‌شود. موارد ناسازگار در سطل می‌مانند." okText="بازیابی همه" cancelText="انصراف" onConfirm={()=>load('restoreAll')}>
 <Button type="primary" size="small" disabled={busy||!!error||!rows.length}>بازیابی همه ({rows.length})</Button></Popconfirm></Space>}
 {mode==='trash'&&paused&&<small style={{color:token.colorWarningText}}>مهلت حذف متوقف است. با فعال‌سازی دوبارهٔ حذف خودکار، مهلت ۷ روزه از نو شروع می‌شود.</small>}
 {result&&<Alert title={result} type="info" showIcon/>}
 {error&&<Alert type="error" showIcon title={error}/>}
 <Space wrap>{mode!=='incident'&&<Input placeholder="جست‌وجو…" allowClear value={query} onChange={e=>setQuery(e.target.value)}/>}<Button disabled={busy} onClick={()=>void load()}>تازه‌سازی</Button>
 {mode==='accounts'&&rows.some(r=>r.Mismatch)&&<Popconfirm title="بازسازی تمام هسته از دیتابیس؟ اتصالات لحظه‌ای قطع می‌شوند." onConfirm={()=>load('sync')}><Button danger disabled={busy}>همگام‌سازی کل هسته</Button></Popconfirm>}</Space>
 <Spin spinning={busy}><div style={{maxHeight:'55vh',overflow:'auto'}}>
 {!busy&&!error&&!filtered.length&&<Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="موردی پیدا نشد"/>}
 {filtered.map((x,i)=>mode==='incident'&&x.At?<details key={x.At+':'+x.PID} open={i===0}
 style={{padding:'10px 12px',borderRadius:10,marginBottom:8,background:token.colorFillAlter,borderInlineStart:'3px solid '+token.colorWarning,overflowWrap:'anywhere'}}>
 <summary style={{cursor:'pointer',lineHeight:1.9}}>
 <bdi style={{fontVariantNumeric:'tabular-nums',fontSize:12,color:token.colorTextSecondary}}>{new Intl.DateTimeFormat('fa-IR-u-ca-persian',{timeZone:'Asia/Tehran',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',second:'2-digit',hourCycle:'h23'}).format(x.At)}</bdi>
 <div style={{fontWeight:600}}>{x.Reason}</div></summary>
 <div dir="ltr" style={{display:'flex',flexWrap:'wrap',gap:6,fontSize:12,marginBlock:6}}>
 <Tag color="blue">Xray {x.Version||'—'}</Tag>{!!x.PID&&<span>PID {x.PID}</span>}<code>{x.Exit}</code></div>
 <div style={{lineHeight:1.9}}>{x.Detail}</div>
 {x.Frames&&<div dir="ltr" style={{fontSize:12,marginBlock:6}}><code>{x.Frames}</code></div>}
 <div style={{marginTop:6,color:token.colorTextSecondary}}>پیشنهاد: {x.Action}</div>
 </details>:<div key={i} style={{padding:12,borderRadius:12,marginBottom:6,background:token.colorFillAlter,borderInlineStart:'3px solid '+(x.Mismatch?token.colorError:token.colorPrimary),display:mode==='trash'?'grid':'flex',gridTemplateColumns:'minmax(0,1fr) auto minmax(0,1fr)',gap:8,alignItems:'center',justifyContent:'space-between',overflowWrap:'anywhere'}}>
 <div><bdi>{x.Email}</bdi> {x.Mismatch&&<Tag color="red">اختلاف</Tag>} {x.Reason}<div style={{fontSize:12,color:token.colorTextSecondary}}>{x.Source}{x.Until&&!paused&&<>مهلت: <bdi>{formatDateTime(x.Until)}</bdi></>}</div></div>
 {mode==='trash'&&<><div style={{textAlign:'center',border:'1px solid '+token.colorErrorBorder,background:token.colorErrorBg,color:token.colorErrorText,borderRadius:8,padding:'3px 9px',fontSize:12}}>
 <div>باقی‌مانده</div><bdi dir="ltr" style={{fontWeight:650,whiteSpace:'nowrap'}}>{x.Unlimited?'∞':x.Remaining==null?'—':x.Remaining===0?'0 B':SizeFormatter.sizeFormat(x.Remaining)}</bdi>
 </div><div style={{justifySelf:'end'}}><Popconfirm title="بازیابی با همان اطلاعات اتصال و مصرف؟" onConfirm={()=>load('restore',x.ID)}><Button type="primary" size="small" disabled={busy}>بازیابی</Button></Popconfirm></div></>}</div>)}
 </div></Spin></div></Modal></>
}
