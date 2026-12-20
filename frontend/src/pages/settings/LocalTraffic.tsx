import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Segmented, Tag, Select, Alert, Empty, Modal, Input, Space, Spin, theme } from 'antd';
import { ArrowDownOutlined, ArrowUpOutlined, EditOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { useMutation, useQuery } from '@tanstack/react-query';
import { HttpUtil, SizeFormatter, TimeFormatter } from '@/utils';
import { Sparkline } from '@/components/viz';

import './LocalTraffic.css';

type Row = { ip: string; users: number; points: [number, number, number, number][] };
type Report = { available: boolean; limited?: boolean; names: Record<string,string>; rows: Row[] };
const api = '/panel/api/server/localTraffic';

export default function LocalTraffic() {
  const { t,i18n } = useTranslation();
  const fa = i18n.language.startsWith('fa');
  const l = (f:string,e:string) => fa ? f : e;
  const { token } = theme.useToken();
  const [unit,setUnit] = useState(() => {
    try { return localStorage.getItem('localTrafficUnit') === 'Mbps' ? 'Mbps' : 'MB/s'; }
    catch { return 'MB/s'; }
  });
  const formatRate = (bytes:number) => {
    const value = bytes * (unit === 'Mbps' ? 8 : 1) / 1e6;
    if (value > 0 && value < 0.001) return '<0.001 ' + unit;
    return value.toFixed(value > 0 && value < 0.1 ? 3 : 2) + ' ' + unit;
  };
  const [range,setRange] = useState(60);
  const [edit,setEdit] = useState<{ip:string;name:string;add:boolean}>();
  const q = useQuery({ queryKey:['local-traffic'], refetchInterval:5000, retry:false, queryFn:async () => {
    const r = await HttpUtil.get<Report>(api,undefined,{silent:true});
    if(!r.success || !r.obj) throw new Error(r.msg);
    return r.obj;
  }});
  const save = useMutation({mutationFn:async ({ip,name}:{ip:string;name:string}) => {
    const r = await HttpUtil.post(api+'/name',{ip,name},{silent:true,headers:{'Content-Type':'application/json'}});
    if(!r.success) throw new Error(r.msg);
  },onSuccess:()=>{setEdit(undefined); void q.refetch();}});
  const names = q.data?.names ?? {};
  const rows = new Map((q.data?.rows ?? []).map(r=>[r.ip,r]));
  Object.keys(names).forEach(ip=>{if(!rows.has(ip)) rows.set(ip,{ip,users:0,points:[]});});
  const live = q.data?.available && !q.isError;
  const start = (ip='') => {save.reset();setEdit({ip,name:names[ip]??'',add:!ip});};
  return <div className="lt-panel" dir={fa?'rtl':undefined} style={{color:token.colorText}}>
    <div className="lt-tools" style={{background:token.colorBgContainer,borderColor:token.colorBorderSecondary}}>
      <strong>{l('ترافیک IPهای لوکال','Local IP traffic')}</strong>
      <div dir="ltr"><Segmented size="small" options={['MB/s','Mbps']} value={unit}
        aria-label={l('واحد سرعت','Speed unit')} onChange={v=>{
          setUnit(v);
          try { localStorage.setItem('localTrafficUnit',v); } catch { /* session only */ }
        }}/></div>
      <Select size="small" value={range} onChange={setRange} options={[
        {value:60,label:l('زنده · ۵ دقیقه','Live · 5 min')},{value:12,label:l('زنده · ۱ دقیقه','Live · 1 min')}]}/>
      <Button size="small" type="primary" icon={<PlusOutlined/>} onClick={()=>start()}>{l('افزودن IP','Add IP')}</Button>
      <Button size="small" icon={<ReloadOutlined/>} loading={q.isFetching} onClick={()=>void q.refetch()} aria-label={l('تازه‌سازی','Refresh')}/>
    </div>
    {q.isPending ? <Spin/> : !live ? <Alert type="warning" showIcon title={l('آمار زنده در دسترس نیست؛ اتصال پنل و هستهٔ Fara نسخهٔ ۳.۹.۳۸ یا جدیدتر را بررسی کنید.','Live stats unavailable. Check connectivity and Fara core 3.9.38 or newer.')}/> :
      q.data?.limited ? <Alert type="warning" title={l('ظرفیت ۵۱۲ آدرس پر شده؛ گزارش ممکن است ناقص باشد.','512 IP limit reached. Results may be incomplete.')}/> : !rows.size && <Empty/>}
    <div className="lt-grid">
    {Array.from(rows.values()).sort((a,b)=>a.ip.localeCompare(b.ip,'en',{numeric:true})).map(({ip,users,points})=>{
      const data = live ? points.slice(-range) : [];
      const up=data.map(p=>p[1]/p[3]), down=data.map(p=>p[2]/p[3]);
      const sent=data.reduce((n,p)=>n+p[1],0), recv=data.reduce((n,p)=>n+p[2],0);
      const seconds=data.reduce((n,p)=>n+p[3],0);
      const ready=live && (seconds>0 || (!users && !q.data?.limited));
      const speed=(v:number)=>ready?formatRate(v):'—';
      const accent=token.colorInfoText, gray=token.colorSuccessText;
      const u=up.at(-1)??0,d=down.at(-1)??0;
      return <section key={ip} className="lt-item" style={{background:token.colorBgContainer,borderColor:token.colorBorderSecondary}}>
        <div className="lt-head">
          <strong dir="auto">{names[ip]||<bdi dir="ltr">{ip}</bdi>}</strong>
          <Button size="small" type="text" icon={<EditOutlined/>} aria-label={l('ویرایش نام','Edit name')} onClick={()=>start(ip)}/>
          <Tag style={{margin:0}} color={live && users?'green':'default'}>{live && (!q.data?.limited || points.length || users)?users:'—'} {l('کاربر متصل','online')}</Tag>
        </div>
        <div className="lt-meta" style={{color:token.colorTextSecondary}}>
          {names[ip] && <bdi dir="ltr">{ip}</bdi>}
          <span>{t('pages.index.peak')} <bdi dir="ltr">{speed(Math.max(0,...up,...down))}</bdi></span>
        </div>
        <div className="lt-rates">
          <span style={{color:accent}}><ArrowUpOutlined/> {t('pages.index.upload')} <bdi dir="ltr">{speed(u)}</bdi></span>
          <span style={{color:gray}}><ArrowDownOutlined/> {t('pages.index.download')} <bdi dir="ltr">{speed(d)}</bdi></span>
        </div>
        {live && (data.length>1 ? <div className="lt-chart">
          <Sparkline data={up} data2={down} labels={data.map(p=>TimeFormatter.formatClock(p[0]))} height={78}
            strokeWidth={1.75} fillOpacity={0.24} showTooltip showLegend={false} valueMax={null}
            stroke={accent} stroke2={gray} name1={t('pages.index.upload')} name2={t('pages.index.download')}
            yFormatter={formatRate} referenceLines={[{y:u,color:accent,dash:'2 4'},{y:d,color:gray,dash:'2 4'}]}/>
        </div> : users>0 && <div style={{padding:14}}>{l('در حال جمع‌آوری نمونه‌ها…','Collecting samples…')}</div>)}
        <div className="lt-foot" style={{borderColor:token.colorBorderSecondary}}>
          <div><small style={{color:token.colorTextSecondary}}>{t('pages.index.sent')}</small><bdi dir="ltr">{ready?SizeFormatter.sizeFormat(sent):'—'}</bdi></div>
          <div><small style={{color:token.colorTextSecondary}}>{t('pages.index.received')}</small><bdi dir="ltr">{ready?SizeFormatter.sizeFormat(recv):'—'}</bdi></div>
          <div><small style={{color:token.colorTextSecondary}}>{t('pages.index.avgWindow')}</small>
            <div className="lt-avg"><bdi dir="ltr" style={{color:accent}}>↑ {speed(seconds?sent/seconds:0)}</bdi>
            <bdi dir="ltr" style={{color:gray}}>↓ {speed(seconds?recv/seconds:0)}</bdi></div></div>
        </div>
      </section>;
    })}
    </div>
    <Modal open={!!edit} title={l('نام‌گذاری IP لوکال','Local IP name')} onCancel={()=>setEdit(undefined)}
      confirmLoading={save.isPending} okText={t('pages.settings.save')} okButtonProps={{disabled:!edit?.ip.trim() || (edit.add && !edit.name.trim())}}
      onOk={()=>edit && save.mutate({ip:edit.ip.trim(),name:edit.name.trim()})}>
      {edit && <Space orientation="vertical" style={{width:'100%'}}>
        <Input dir="ltr" placeholder="10.30.3.1" disabled={!edit.add} value={edit.ip} onChange={e=>setEdit({...edit,ip:e.target.value})}/>
        <Input maxLength={64} allowClear placeholder={l('مثلاً دیتاسنتر تهران','Datacenter name')} value={edit.name} onChange={e=>setEdit({...edit,name:e.target.value})}/>
        {!edit.add && <small>{l('برای حذف نام، آن را خالی و ذخیره کنید.','Clear and save to remove this name.')}</small>}
        {save.isError && <Alert type="error" title={l('ذخیره نشد. IP خصوصی و نام را بررسی کنید.','Could not save. Check the private IP and name.')}/>}
      </Space>}
    </Modal>
  </div>;
}
