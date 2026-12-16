import {useState} from 'react';
import {Button,Modal,Tag,Alert,Input,Popconfirm,Empty,Space,Spin,theme} from 'antd';
import {DeleteOutlined,AuditOutlined,HistoryOutlined,BranchesOutlined} from '@ant-design/icons';
import { HttpUtil } from '@/utils';
import {usePanelDateTime} from '@/hooks/usePanelDateTime';
type Item={ID?:number;Email?:string;Reason?:string;Source?:string;Mismatch?:boolean;Until?:number};
const modes={trash:['سطل زباله',DeleteOutlined],accounts:['بررسی کاربران',AuditOutlined],routes:['تداخل مسیرها',BranchesOutlined],incident:['آخرین قطعی',HistoryOutlined]} as const;
async function call<T>(action:string,ID?:number){
 const r=await HttpUtil.post<T>('/panel/api/server/diagnose/'+action,{ID},{silent:true,headers:{'Content-Type':'application/json'}});
 if(!r.success)throw Error(r.msg||'درخواست ناموفق بود');
 return r.obj;
}
export async function preflight(){
 try{await call('check');return '✓ فایل پیکربندی فعلی با هستهٔ نصب‌شده معتبر است. این آزمون، سازگاری نسخهٔ بعدی پنل را تضمین نمی‌کند.'}
 catch{return '⚠ بررسی فایل فعلی با هسته موفق نشد. پیش از ادامه تنظیمات و وضعیت هسته را بررسی کنید.'}
}
export default function PanelChecks({mode,refresh}:{mode:keyof typeof modes;refresh?:()=>void}){
 const [open,setOpen]=useState(false),[busy,setBusy]=useState(false),[error,setError]=useState(''),[query,setQuery]=useState(''),[rows,setRows]=useState<Item[]>([]);
 const [title,Icon]=modes[mode];const {token}=theme.useToken();const {formatDateTime}=usePanelDateTime();
 async function load(action?:string,id?:number){
 setBusy(true);setError('');
 try{
 if(action){await call(action,id);refresh?.()}
 const data=await call<Item[]|string[]|string>(mode);
 setRows(typeof data==='string'?(data?[{Reason:data}]:[]):(data??[]).map(x=>typeof x==='string'?{Reason:x}:x).sort((a:Item,b:Item)=>Number(!!b.Mismatch)-Number(!!a.Mismatch)))
 }catch(e){setError(String(e))}finally{setBusy(false)}
 }
 const filtered=rows.filter(x=>[x.Email,x.Reason,x.Source].join(' ').toLowerCase().includes(query.toLowerCase()));
 return <><Button size="small" color={mode==='trash'?'red':'blue'} variant="filled" icon={<Icon/>} onClick={()=>{setOpen(true);setQuery('');setRows([]);void load()}}>{title}</Button>
 <Modal open={open} title={title} width={680} footer={null} onCancel={()=>setOpen(false)} mask={{closable:!busy}}>
 <div dir="rtl" style={{display:'grid',gap:10}}>
 <small style={{color:token.colorTextSecondary}}>{{trash:'حذف تکی و گروهی · مهلت بازیابی ۷ روز · اطلاعات اتصال قبلی دوباره معتبر می‌شود.',accounts:'فقط موارد نیازمند بررسی · مقایسهٔ کاربران اینباندهای محلی با هسته؛ آفلاین بودن به‌تنهایی خطا نیست.',routes:'بررسی قوانین ذخیره‌شده با مقصد مشترک؛ ترتیب و شرط‌های دیگر ممکن است عمدی باشند.',incident:'آخرین توقف غیرمنتظره از زمان شروع پنل · ساعت ایران'}[mode]}</small>
 {error&&<Alert type="error" showIcon title={error}/>}
 <Space wrap>{mode!=='incident'&&<Input placeholder="جست‌وجو…" allowClear value={query} onChange={e=>setQuery(e.target.value)}/>}<Button disabled={busy} onClick={()=>void load()}>تازه‌سازی</Button>
 {mode==='accounts'&&rows.some(r=>r.Mismatch)&&<Popconfirm title="بازسازی تمام هسته از دیتابیس؟ اتصالات لحظه‌ای قطع می‌شوند." onConfirm={()=>load('sync')}><Button danger disabled={busy}>همگام‌سازی کل هسته</Button></Popconfirm>}</Space>
 <Spin spinning={busy}><div style={{maxHeight:'55vh',overflow:'auto'}}>
 {!busy&&!error&&!filtered.length&&<Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="موردی پیدا نشد"/>}
 {filtered.map((x,i)=><div key={i} style={{padding:12,borderRadius:12,marginBottom:6,background:token.colorFillAlter,borderInlineStart:'3px solid '+(x.Mismatch?token.colorError:token.colorPrimary),display:'flex',gap:8,alignItems:'center',justifyContent:'space-between',overflowWrap:'anywhere'}}>
 <div><bdi>{x.Email}</bdi> {x.Mismatch&&<Tag color="red">اختلاف</Tag>} {x.Reason}<div style={{fontSize:12,color:token.colorTextSecondary}}>{x.Source}{x.Until&&<>مهلت: <bdi>{formatDateTime(x.Until)}</bdi></>}</div></div>
 {mode==='trash'&&<Popconfirm title="بازیابی با همان اطلاعات اتصال و مصرف؟" onConfirm={()=>load('restore',x.ID)}><Button type="primary" size="small" disabled={busy}>بازیابی</Button></Popconfirm>}</div>)}
 </div></Spin></div></Modal></>
}
