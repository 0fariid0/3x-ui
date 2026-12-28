import {useEffect,useState} from 'react';
import {useTranslation} from 'react-i18next';
import {Button,Select,Input,Tag,Alert,Pagination,Space} from 'antd';
import {HttpUtil} from '@/utils';
import type {RoutingRule} from './RuleFormModal';
type Entry={kind:string;value:string};
type Result={outboundTag:string;matched:boolean;protocol:string;addresses?:Record<string,string>;egress?:{ipv4?:string;ipv6?:string;country?:string}};
const domains=(rule?:RoutingRule)=>Array.isArray(rule?.domain)?rule.domain:(rule?.domain||'').split(',').map(d=>d.trim()).filter(Boolean);
function host(value:string){
 const name=value.trim().replace(/^(full|domain):/i,'');
 if(!name||/[\s:/@?#%\\]/.test(name))return '';
 try{const h=new URL('https://'+name).hostname;return h.includes('.')&&!/^[\d.]+$/.test(h)?h:''}catch{return ''}
}
export default function RouteAudit({rules,add,request}:{rules:RoutingRule[];add:(index:number,value:string)=>void;request:{port:number;network:string;inboundTag:string;protocol:string}}){
 const fa=useTranslation().i18n.language.startsWith('fa');
 const tr=(a:string,b:string)=>fa?a:b;
 const options=rules.flatMap((rule,index)=>rule.enabled===false||!rule.outboundTag||!domains(rule).length?[]:[{value:index,label:'#'+(index+1)+' · '+rule.outboundTag+' · '+domains(rule).slice(0,2).join(', ')}]);
 const [index,choose]=useState<number>();
 const idx=options.find(o=>o.value===index)?.value??options[0]?.value;
 const rule=rules[idx];
 const [token,pick]=useState('');
 const [page,setPage]=useState(1);
 const [entries,show]=useState<{total:number;items:Entry[]}>({total:0,items:[]});
 const [query,filter]=useState('');
 const [name,setName]=useState('');
 const [busy,wait]=useState(false);
 const [result,set]=useState<{name:string;data:Result;key:string}>();
 const [failed,fail]=useState(false);
 const key=JSON.stringify([idx,rule,request]);
 const data=result?.key===key?result.data:undefined;
 const list=domains(rule);
 const geo=token.match(/^(?:geosite:|ext:([^:]+):)([^@]+)/i);
 useEffect(()=>{
   show({items:[],total:0});fail(false);
   const match=token.match(/^(?:geosite:|ext:([^:]+):)([^@]+)/i);
   if(!match)return;
   let live=true;
   const timer=setTimeout(async()=>{
    const msg=await HttpUtil.get<{items:Entry[];total:number}>('/panel/api/xray/geodata/entries',{file:match[1]||'geosite.dat',code:match[2],q:query,limit:8,offset:(page-1)*8},{silent:true});
    if(live){if(msg.success&&msg.obj)show(msg.obj);else fail(true)}
   },250);
   return ()=>{live=false;clearTimeout(timer)};
 },[token,query,page]);
 async function test(value:string){
   const h=host(value);if(!h||busy)return;
   wait(true);set(undefined);setName(h);
   try{
    const msg=await HttpUtil.post<Result>('/panel/api/xray/routeTest',{...request,domain:h,inspect:'1'},{timeout:35000});
    if(msg.success&&msg.obj)set({name:h,data:msg.obj,key});
   }finally{wait(false)}
 }
 if(!options.length||!rule)return null;
 const items=geo?entries.items:list.filter(v=>!token||v===token).map(value=>({value,kind:value.split(':')[0]}));
 const mismatch=data?.outboundTag!==rule.outboundTag;
 const ipDiff=Object.values(data?.addresses||{}).some(v=>v&&v!==data?.outboundTag);
 const edge=[data?.egress?.ipv4,data?.egress?.ipv6,data?.egress?.country].filter(Boolean).join(' · ');
 return <section style={{background:'var(--ant-color-fill-quaternary)',padding:12,borderRadius:12,display:'grid',gridTemplateColumns:'minmax(0,1fr)',gap:9}}>
 <strong>{tr('بررسی مسیر دامنه‌ها','Domain route audit')}</strong>
 <Select style={{width:'100%'}} value={idx} disabled={busy} options={options} onChange={i=>{choose(i);pick('');set(undefined);filter('');setPage(1)}}/>
 <Select allowClear showSearch placeholder={tr('همه دامنه‌ها و دسته‌ها','Domains and categories')} value={token||undefined} options={list.map(v=>({label:v,value:v}))} onChange={v=>{pick(v||'');filter('');setPage(1)}}/>
 {geo&&<Input placeholder={tr('جست‌وجو در دسته','Search category')} value={query} onChange={e=>{filter(e.target.value);setPage(1)}}/>}
 {failed&&<Alert type="warning" title={tr('دریافت دامنه‌ها ناموفق بود','Category unavailable')}/>}
 <div style={{maxHeight:236,overflow:'auto'}}>
 {items.map(({value,kind},i)=><div key={i+value} style={{display:'flex',gap:6,alignItems:'center',paddingBlock:4,borderBottom:'1px solid var(--ant-color-border-secondary)'}}>
 <bdi style={{flex:1,minWidth:0,overflowWrap:'anywhere'}}>{value}</bdi>
 {/^(geosite:|ext:)/i.test(value)?<Button size="small" onClick={()=>{pick(value);setPage(1)}}>{tr('دامنه‌ها','Browse')}</Button>:
 <Button size="small" disabled={!host(value)||busy||['regexp','keyword','plain'].includes(kind)} onClick={()=>void test(value)}>{tr('تست','Test')}</Button>}</div>)}
 </div>
 {geo&&entries.total>8&&<Pagination simple pageSize={8} current={page} total={entries.total} onChange={setPage} showSizeChanger={false}/>}
 <Space.Compact style={{width:'100%'}}><Input dir="ltr" value={name} disabled={busy} onChange={e=>{setName(e.target.value);set(undefined)}} placeholder="example.com" onPressEnter={()=>void test(name)}/>
 <Button type="primary" loading={busy} disabled={!host(name)} onClick={()=>void test(name)}>{tr('تست مسیر','Test route')}</Button></Space.Compact>
 {data&&result&&<div style={{overflowWrap:'anywhere'}}>
 <Alert type={mismatch||ipDiff?'warning':'success'} title={mismatch?tr('مسیر دامنه با قانون انتخابی متفاوت است','Different domain route'):ipDiff?tr('احتمال اختلاف مسیر در اتصال بدون نام دامنه','IP-only route differs'):tr('مسیر دامنه مطابق قانون است','Domain route matches')}/>
 <p><bdi>{result.name}</bdi> → <Tag color="blue">{data.outboundTag||'?'}</Tag>{!data.matched&&tr('پیش‌فرض','Default')}</p>
 <strong>{tr('IP خروجی آزمایشی: ','Probe exit IP: ')}</strong><bdi>{data.protocol==='blackhole'?tr('مسدود','Blocked'):edge||tr('نامشخص','Unknown')}</bdi>
 {Object.entries(data.addresses||{}).map(([ip,tag])=><div key={ip} dir="ltr" style={{marginTop:5}}><bdi>{result.name}</bdi> · {ip} → <Tag color={tag&&tag!==data.outboundTag?'orange':'default'}>{tag||'?'}</Tag>{tag&&tag!==data.outboundTag&&<small>{tr('اختلاف مسیر IP','IP route differs')}</small>}</div>)}
 {!Object.keys(data.addresses||{}).length&&<p>{tr('IP مقصد از DNS دریافت نشد','No DNS addresses')}</p>}
 {!list.includes('full:'+result.name)&&<Button size="small" style={{marginTop:8}} onClick={()=>add(idx,'full:'+result.name)}>{tr('افزودن به همین قانون','Add to this rule')}</Button>}
 </div>}
 <small>{tr('تست روی هسته فعال با پورت و اینباند بالا انجام می‌شود. IP خروجی از تست مجزای خروجی با Cloudflare است. مسیر IP بدون نام، نشتی قطعی را ثابت نمی‌کند. پس از افزودن، ترتیب قوانین را بررسی و ذخیره کنید.','Uses live rules and inputs above. Exit IP is a separate Cloudflare probe. IP-only differences do not prove leakage. Check rule order and save edits.')}</small>
 </section>
}
