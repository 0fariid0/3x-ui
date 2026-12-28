import {useEffect,useState} from 'react';
import {Button,Checkbox,Input,InputNumber,Modal,Space,Tag} from 'antd';
import {useTranslation} from 'react-i18next';
import {HttpUtil} from '@/utils';
type Obj=Record<string,unknown>;
const api='/panel/api/xray/';
export default function ManagedOutbound({item,used,quick,onSave,close}:{item:Obj;used:unknown[];quick:boolean;onSave:(o:Obj,q:boolean)=>void;close:()=>void}){
 const fa=useTranslation().i18n.language.startsWith('fa');
 const ov=item.protocol==='openvpn';
 const s=(item.settings||{}) as Obj, stream=(item.streamSettings||{}) as Obj, m=(stream.masqueSettings||{}) as Obj;
 const [tag,T]=useState(String(item.tag||''));
 const [route,R]=useState(quick);
 const [profile,P]=useState(String(s.profile||''));
 const [user,U]=useState(String((ov?s.username:m.user)||''));
 const [pass,W]=useState(String((ov?s.password:m.pass)||''));
 const [host,H]=useState(String(s.address||''));
 const [port,N]=useState(Number(s.port||443));
 const [path,A]=useState(String(m.path||'/.well-known/masque/ip/*/*/'));
 const [status,S]=useState('');
 const [report,F]=useState('');
 const [busy,B]=useState(false);
 async function refresh(){
 const res=await HttpUtil.get<Record<string,{state:string;error?:string}>>(api+'openvpnStatus',{}, {silent:true});
 const info=res.obj?.[String(item.tag)];
 S(info?[info.state,info.error].filter(Boolean).join(' · '):'');
 }
 useEffect(()=>{if(ov&&item.tag)void refresh()},[]);
 async function save(checkOnly:boolean){
 const settings={...s,profile,username:user,password:pass};
 if(ov){
 B(true);const res=await HttpUtil.post<{validated:boolean;terminal?:{line:number;code:string;directive:string}}>(api+'openvpnPreflight',settings,{headers:{'Content-Type':'application/json'}});B(false);
 const err=res.obj?.terminal;
 F(res.obj?.validated?'✓ OK':err?[err.line,err.directive,err.code].join(' · '):res.msg||'Invalid profile');
 if(!res.success||!res.obj?.validated||checkOnly)return;
 }
 onSave(ov?{...item,tag,settings}:{...item,tag,settings:{...s,address:host,port},streamSettings:{...stream,network:'masque',security:'tls',tlsSettings:{serverName:host,alpn:['h3'],...(stream.tlsSettings||{})},masqueSettings:{...m,host:m.host||host,path,user,pass}}},route)
 }
 return <Modal open title={ov?'OpenVPN · Experimental':'MASQUE'} onCancel={close} onOk={()=>void save(false)} confirmLoading={busy} okButtonProps={{disabled:!tag.trim()||tag.trim()!==tag||used.includes(tag)||(ov?!profile:!host||!port)}}>
 <Space orientation="vertical" style={{width:'100%'}}>
 <Input placeholder="Tag" value={tag} onChange={e=>T(e.target.value)} status={used.includes(tag)?'error':undefined}/>
 {ov?<><input type="file" accept=".ovpn" style={{maxWidth:'100%'}} onChange={async e=>{const file=e.target.files?.[0];if(file){P(await file.text());F('')}}}/>
 <Input.TextArea dir="ltr" rows={5} value={profile} placeholder=".ovpn" onChange={e=>{P(e.target.value);F('')}}/></>:<>
 <Input placeholder="Host" value={host} onChange={e=>H(e.target.value)}/><InputNumber min={1} max={65535} value={port} onChange={n=>N(n||0)}/><Input placeholder="Path" value={path} onChange={e=>A(e.target.value)}/></>}
 <Input placeholder="Username" autoComplete="off" value={user} onChange={e=>{U(e.target.value);F('')}}/>
 <Input.Password placeholder="Password" autoComplete="new-password" value={pass} onChange={e=>{W(e.target.value);F('')}}/>
 {ov&&<Space wrap><Button loading={busy} onClick={()=>void save(true)}>{fa?'بررسی پروفایل':'Preflight'}</Button>{report}
 {!!item.tag&&<><Button onClick={()=>void refresh()}>{fa?'وضعیت':'Status'}</Button>{status&&<><Tag>{status}</Tag><Button onClick={async()=>{await HttpUtil.post(api+'reconnectOpenVPN',{tag:item.tag});void refresh()}}>{fa?'اتصال مجدد':'Reconnect'}</Button></>}</>}</Space>}
 <Checkbox checked={route} onChange={e=>R(e.target.checked)}>{fa?'نمایش در مسیریابی':'Quick routing'}</Checkbox>
 </Space></Modal>
}
