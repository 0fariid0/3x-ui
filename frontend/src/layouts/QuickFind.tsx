import {useEffect,useState} from 'react';
import {Modal,Select} from 'antd';
import {useTranslation} from 'react-i18next';
import {useInboundOptions} from '@/api/queries/useInboundOptions';
import {HttpUtil} from '@/utils';

type Entry={key:string;title:string};
export default function QuickFind({pages,go,close}:{pages:Entry[];go:(path:string)=>void;close:()=>void}){
  const {t,i18n}=useTranslation();
  const fa=i18n.language.startsWith('fa');
  const {data:inbounds=[]}=useInboundOptions();
  const [query,search]=useState('');
  const q=query.trim().toLowerCase();
  const [result,setResult]=useState<{query:string;users:string[];error?:boolean}>();
  useEffect(()=>{
    if(!q)return;
    const controller=new AbortController();
    const timer=setTimeout(async()=>{
      try{
        const res=await HttpUtil.get<{items:{email:string}[]}>('/panel/api/clients/list/paged?page=1&pageSize=8&search='+encodeURIComponent(q),undefined,{silent:true,signal:controller.signal});
        if(!res?.success || !Array.isArray(res.obj?.items))throw Error();
        if(!controller.signal.aborted)setResult({query:q,users:res.obj.items.map(c=>c.email)});
      }catch{
        if(!controller.signal.aborted)setResult({query:q,users:[],error:true});
      }
    },300);
    return ()=>{clearTimeout(timer);controller.abort();};
  },[q]);
  const options=[
    ...pages.filter(p=>(p.title+' '+p.key).toLowerCase().includes(q)).map(p=>({value:p.key,label:p.title})),
    ...(q?inbounds.filter(b=>[b.remark,b.protocol,b.port].join(' ').toLowerCase().includes(q)).slice(0,6).map(b=>({
      value:'/inbounds?findId='+b.id,label:t('menu.inbounds')+' · '+[b.remark,b.protocol,b.port].join(' ')
    })):[]),
    ...(q && result?.query===q?result.users.map(email=>({value:'/clients?edit='+encodeURIComponent(email),label:t('menu.clients')+' · '+email})):[])
  ];
  return <Modal open onCancel={close} title={fa?'جست‌وجوی سریع':'Quick search'} footer={null}>
    <Select style={{width:'100%'}} showSearch={{filterOption:false,onSearch:search}} autoFocus defaultOpen
      placeholder={fa?'کاربر، اینباند یا تنظیمات…':'Client, inbound or settings…'}
      loading={!!q&&result?.query!==q} options={options} listHeight={240}
      onSelect={(value:string)=>{close();go(value);}}/>
    {q && result?.query===q && result.error && <p>{fa?'خطا در جست‌وجوی کاربران':'Client search failed'}</p>}
  </Modal>;
}
