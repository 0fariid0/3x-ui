import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Card, Tag, Select, Alert, Empty, Modal, Input, Space, Spin, theme } from 'antd';
import { ArrowDownOutlined, ArrowUpOutlined, EditOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { useMutation, useQuery } from '@tanstack/react-query';
import { HttpUtil, SizeFormatter, TimeFormatter } from '@/utils';
import { Sparkline } from '@/components/viz';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import '../index/IndexPage.css';

type Row = { ip: string; users: number; points: [number, number, number, number][] };
type Report = { available: boolean; limited?: boolean; names: Record<string,string>; rows: Row[] };
const api = '/panel/api/server/localTraffic';

export default function LocalTraffic() {
  const { t,i18n } = useTranslation();
  const fa = i18n.language.startsWith('fa');
  const l = (f:string,e:string) => fa ? f : e;
  const { token } = theme.useToken();
  const { isMobile } = useMediaQuery();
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
  return <div className="index-page" style={{display:'grid',gridTemplateColumns:'minmax(0,1fr)',gap:12}}>
    <Space wrap>
      <strong>{l('ترافیک IPهای لوکال','Local IP traffic')}</strong>
      <Select size="small" value={range} onChange={setRange} options={[
        {value:60,label:l('زنده · ۵ دقیقه','Live · 5 min')},{value:12,label:l('زنده · ۱ دقیقه','Live · 1 min')}]}/>
      <Button size="small" type="primary" icon={<PlusOutlined/>} onClick={()=>start()}>{l('افزودن IP','Add IP')}</Button>
      <Button size="small" icon={<ReloadOutlined/>} loading={q.isFetching} onClick={()=>void q.refetch()} aria-label={l('تازه‌سازی','Refresh')}/>
    </Space>
    <small>{l('هر حساب در هر IP یک بار شمرده می‌شود. سرعت و حجم از دید کاربر، در بازهٔ انتخابی و با به‌روزرسانی هر ۵ ثانیه است.','Distinct accounts per IP. Client-side rates and totals for the selected window, refreshed every 5 seconds.')}</small>
    {q.isPending ? <Spin/> : !live ? <Alert type="warning" showIcon title={l('آمار زنده در دسترس نیست؛ اتصال پنل و هستهٔ Fara نسخهٔ ۳.۹.۳۸ یا جدیدتر را بررسی کنید.','Live stats unavailable. Check connectivity and Fara core 3.9.38 or newer.')}/> :
      q.data?.limited ? <Alert type="warning" title={l('ظرفیت ۵۱۲ آدرس پر شده؛ گزارش ممکن است ناقص باشد.','512 IP limit reached. Results may be incomplete.')}/> : !rows.size && <Empty/>}
    {Array.from(rows.values()).sort((a,b)=>a.ip.localeCompare(b.ip,'en',{numeric:true})).map(({ip,users,points})=>{
      const data = live ? points.slice(-range) : [];
      const up=data.map(p=>p[1]/p[3]), down=data.map(p=>p[2]/p[3]);
      const sent=data.reduce((n,p)=>n+p[1],0), recv=data.reduce((n,p)=>n+p[2],0);
      const seconds=data.reduce((n,p)=>n+p[3],0);
      const ready=live && (seconds>0 || (!users && !q.data?.limited));
      const speed=(v:number)=>ready?SizeFormatter.speedFormat(v):'—';
      const accent=token.colorPrimary, gray=token.colorTextTertiary;
      const u=up.at(-1)??0,d=down.at(-1)??0;
      return <Card key={ip} hoverable styles={{body:{padding:0}}}>
        <div className="ov-wide-head">
          <div style={{minWidth:0,overflowWrap:'anywhere'}}>
            <Space wrap>
              <strong dir="auto">{names[ip]||ip}</strong>
              <Button size="small" type="text" icon={<EditOutlined/>} aria-label={l('ویرایش نام','Edit name')} onClick={()=>start(ip)}/>
              <Tag color={live && users?'green':'default'}>{live && (!q.data?.limited || points.length || users)?users:'—'} {l('کاربر متصل','online')}</Tag>
            </Space>
            <div className="ov-sub">{names[ip] && <bdi dir="ltr">{ip} · </bdi>}{t('pages.index.peak')} <bdi dir="ltr">{speed(Math.max(0,...up,...down))}</bdi></div>
          </div>
          <div className="ov-wide-legend" style={{flexWrap:'wrap',gap:12}}>
            <div className="ov-legend-label"><ArrowUpOutlined style={{color:accent}}/>{t('pages.index.upload')} <bdi className="ov-legend-num" dir="ltr">{speed(u)}</bdi></div>
            <div className="ov-legend-label"><ArrowDownOutlined style={{color:gray}}/>{t('pages.index.download')} <bdi className="ov-legend-num" dir="ltr">{speed(d)}</bdi></div>
          </div>
        </div>
        {live && (data.length>1 ? <div className="ov-wide-chart">
          <Sparkline data={up} data2={down} labels={data.map(p=>TimeFormatter.formatClock(p[0]))} height={isMobile?108:145}
            strokeWidth={1.75} fillOpacity={0.24} showTooltip showLegend={false} valueMax={null}
            stroke={accent} stroke2={gray} name1={t('pages.index.upload')} name2={t('pages.index.download')}
            yFormatter={SizeFormatter.speedFormat} referenceLines={[{y:u,color:accent,dash:'2 4'},{y:d,color:gray,dash:'2 4'}]}/>
        </div> : users>0 && <div style={{padding:14}}>{l('در حال جمع‌آوری نمونه‌ها…','Collecting samples…')}</div>)}
        <div className="ov-wide-foot" style={{flexWrap:'wrap'}}>
          <div><div className="ov-kicker">{t('pages.index.sent')}</div><div dir="ltr" className="ov-foot-value">{ready?SizeFormatter.sizeFormat(sent):'—'}</div></div>
          <span className="ov-foot-sep"/>
          <div><div className="ov-kicker">{t('pages.index.received')}</div><div dir="ltr" className="ov-foot-value">{ready?SizeFormatter.sizeFormat(recv):'—'}</div></div>
          <span className="ov-foot-sep"/>
          <div style={{flexBasis:isMobile?'100%':'auto'}}><div className="ov-kicker">{t('pages.index.avgWindow')}</div>
            <div className="ov-foot-value" dir="ltr">↑ {speed(seconds?sent/seconds:0)} ↓ {speed(seconds?recv/seconds:0)}</div></div>
        </div>
      </Card>;
    })}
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
