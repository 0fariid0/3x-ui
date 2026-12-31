import { useQueryClient } from '@tanstack/react-query';
import { keys } from '@/api/queryKeys';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Switch, Input, Button, Empty, message, Modal, Popconfirm, Select, Spin, Tabs, Tag, Tooltip, theme } from 'antd';
import {
  AlertOutlined,
  AppstoreOutlined,
  AreaChartOutlined,
  GlobalOutlined,
  DeleteOutlined,
  EditOutlined,
  HistoryOutlined,
} from '@ant-design/icons';

import { HttpUtil, SizeFormatter } from '@/utils';
import { Sparkline } from '@/components/viz';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { usePanelDateTime } from '@/hooks/usePanelDateTime';
import { useWebSocket } from '@/hooks/useWebSocket';
import { TRAFFIC_POLL_INTERVAL_S } from '@/lib/traffic/poll-interval';
import './ClientUsageModal.css';
import ClientHistoryDetails from './ClientHistoryDetails';
import { visibleClientEvents, isServiceChange } from '@/lib/clients/history';

interface ApiMsg<T> { success?: boolean; msg?: string; obj?: T; }
interface DailyUsage { day: string; up: number; down: number; total: number; }
interface HourlyUsage { hour: number; up: number; down: number; total: number; bytes: number; }
interface TimelineUsage { bucketStart: number; up: number; down: number; total: number; }
interface ReportIP { id: number; ip: string; firstSeen: number; lastSeen: number; seenCount: number; }
interface ReportApp { id: number; appName: string; version?: string; os?: string; userAgent?: string; format?: string; requestCount?: number; firstSeen?: number; lastSeen?: number; }
interface ReportHost { id: number; inboundId: number; remark?: string; address?: string; port?: number; lastSeen?: number; }
interface ReportInbound { id: number; tag: string; remark?: string; protocol?: string; port?: number; nodeId?: number; online?: boolean; lastSeen?: number; }
interface InboundSpeed { up: number; down: number; seenAt: number; }
interface TrafficDelta { Tag?: string; Up?: number; Down?: number; IsInbound?: boolean; }
interface DestinationSummary { service: string; owner?: string; connections: number; destinations: number; lastSeen: number; active: boolean; activeDestinations: number; }
type Rate = [number,number];
interface LiveRates {state:string; services?:Record<string,Rate>; sites?:Record<string,Rate>; labels?:Record<string,string>; limited?:boolean}
interface DestinationItem { key: string; service: string; owner?: string; domain?: string; ip?: string; port?: number; protocol?: string; confidence: string; connections: number; firstSeen: number; lastSeen: number; active: boolean; }
interface ReportEvent { id: number; kind: string; summary: string; details?: string; createdAt: number; }
interface ReportAnomaly {
  id: number;
  kind: string;
  action: string;
  status: string;
  details?: string;
  observedBytesPerMin?: number;
  thresholdBytesPerMin?: number;
  ipCount?: number;
  createdAt: number;
  resolvedAt?: number;
}

export interface ClientInsightReport {
  email: string;
  days: number;
  hours: number;
  rangeStart: number;
  rangeEnd: number;
  lastOnline: number;
  recentIpCount: number;
  recentIps: ReportIP[];
  apps: ReportApp[];
  hosts: ReportHost[];
  connectedInbounds: ReportInbound[];
  dailyUsage: DailyUsage[];
  hourlyUsage: HourlyUsage[];
  timelineUsage: TimelineUsage[];
  totalUp: number;
  totalDown: number;
  totalUsage: number;
  averageDaily: number;
  peakDay?: string;
  peakDayBytes: number;
  peakHour: number;
  peakHourBytes: number;
  peakMinuteBytes: number;
  latestMinuteBytes: number;
  activeDays: number;
  activeMinutes: number;
  firstDataAt: number;
  lastDataAt: number;
  events: ReportEvent[];
  anomalies: ReportAnomaly[];
  destinationTracking: boolean;
  destinationSummaries: DestinationSummary[];
  destinations: DestinationItem[];
}

interface ClientUsageModalProps {
  open: boolean;
  email: string | null;
  initialDays?: number;
  onClose: () => void;
  onEdit?: (email: string) => void | Promise<void>;
}

type RangeValue = '12h' | '24h' | '7d' | '14d' | '30d' | '60d' | '90d' | '180d' | '365d';

const AUTO_REFRESH_INTERVAL_MS = 5_000;

const RANGE_OPTIONS: { value: RangeValue; label: string }[] = [
  { value: '12h', label: '12h' },
  { value: '24h', label: '24h' },
  { value: '7d', label: '7d' },
  { value: '14d', label: '14d' },
  { value: '30d', label: '30d' },
  { value: '60d', label: '60d' },
  { value: '90d', label: '90d' },
  { value: '180d', label: '180d' },
  { value: '365d', label: '365d' },
];

function initialRange(initialDays: number): RangeValue {
  if (initialDays === 1) return '24h';
  const value = `${initialDays}d` as RangeValue;
  return RANGE_OPTIONS.some((option) => option.value === value) ? value : '24h';
}

function rangeQuery(range: RangeValue): string {
  return range.endsWith('h')
    ? `hours=${Number.parseInt(range, 10)}`
    : `days=${Number.parseInt(range, 10)}`;
}

export default function ClientUsageModal({ open, email, initialDays = 1, onClose, onEdit }: ClientUsageModalProps) {
  const { t } = useTranslation();
  const { token } = theme.useToken();
  const panelDateTime = usePanelDateTime();
  const { isMobile } = useMediaQuery();
  const [range, setRange] = useState<RangeValue>(() => initialRange(initialDays));
  const [activeTab, setActiveTab] = useState('usage');
  const [report, setReport] = useState<ClientInsightReport | null>(null);
  const [loading, setLoading] = useState(false);
  const queryClient=useQueryClient();
  const [saving,setSaving]=useState(false);
  const [query,setQuery]=useState('');
  const [live,setLive]=useState<LiveRates>();
  const tracking=report?.destinationTracking;
  useEffect(()=>{setQuery('')},[email,open]);
  useEffect(()=>{
    setLive(undefined);
    if(!open || !email || !tracking || activeTab!=='destinations') return;
    let stopped=false, timer=0;
    async function read(){
      if(!document.hidden){
        const r=await HttpUtil.get<LiveRates>('/panel/api/clients/destinationRates/'+encodeURIComponent(email!),undefined,{silent:true});
        if(stopped)return;
        setLive(r.success && r.obj ? r.obj : {state:'unavailable'});
      }else setLive(undefined);
      timer=window.setTimeout(read,3000);
    }
    void read();
    return ()=>{stopped=true; window.clearTimeout(timer)};
  },[email,open,tracking,activeTab]);
  const [resettingDestinations, setResettingDestinations] = useState(false);
  const [inboundSpeeds, setInboundSpeeds] = useState<Record<string, InboundSpeed>>({});

  useWebSocket({
    traffic: (payload) => {
      if (!payload || typeof payload !== 'object') return;
      const event = payload as { traffics?: TrafficDelta[]; nodeTraffics?: TrafficDelta[] };
      const deltas = [...(Array.isArray(event.traffics) ? event.traffics : []), ...(Array.isArray(event.nodeTraffics) ? event.nodeTraffics : [])];
      if (deltas.length === 0) return;
      const seenAt = Date.now();
      setInboundSpeeds((previous) => {
        const next = { ...previous };
        for (const delta of deltas) {
          const tag = typeof delta?.Tag === 'string' ? delta.Tag : '';
          if (!tag || delta.IsInbound === false) continue;
          next[tag] = {
            up: Math.max(0, Number(delta.Up) || 0) / TRAFFIC_POLL_INTERVAL_S,
            down: Math.max(0, Number(delta.Down) || 0) / TRAFFIC_POLL_INTERVAL_S,
            seenAt,
          };
        }
        return next;
      });
    },
  });

  useEffect(() => {
    if (open) {
      setRange(initialRange(initialDays));
      setActiveTab('usage');
    }
  }, [open, initialDays, email]);

  const load = useCallback(async (background = false) => {
    if (!open || !email) return;
    if (!background) setLoading(true);
    try {
      const [msg, onlinesMsg] = await Promise.all([
        HttpUtil.get(
          `/panel/api/clients/report/${encodeURIComponent(email)}?${rangeQuery(range)}`,
          undefined,
          { silent: true },
        ) as Promise<ApiMsg<ClientInsightReport>>,
        HttpUtil.post('/panel/api/clients/onlines', undefined, { silent: true })
          .catch(() => null) as Promise<ApiMsg<string[]> | null>,
      ]);
      if (msg?.success && msg.obj) {
        const clientOnline = !!onlinesMsg?.success
          && Array.isArray(onlinesMsg.obj)
          && onlinesMsg.obj.includes(email);
        setReport({
          ...msg.obj,
          connectedInbounds: Array.isArray(msg.obj.connectedInbounds) ? msg.obj.connectedInbounds : [],
          destinations: msg.obj.destinations.map((item) => ({ ...item, active: clientOnline && item.active })),
          destinationSummaries: msg.obj.destinationSummaries.map((item) => ({
            ...item,
            active: clientOnline && item.active,
            activeDestinations: clientOnline ? item.activeDestinations : 0,
          })),
        });
      } else if (!background) {
        setReport(null);
      }
    } catch (_) {
      if (!background) setReport(null);
    } finally {
      if (!background) setLoading(false);
    }
  }, [open, email, range]);

  // Keep the usage/statistics modal live while it stays open. The previous
  // implementation only refreshed the Destinations tab every 15 seconds, so
  // traffic totals/charts and the other report tabs stayed frozen until the
  // modal was closed and opened again. Run an immediate foreground fetch, then
  // refresh the whole report silently every five seconds. Recursive timeout
  // scheduling avoids piling up overlapping background requests on slow links.
  useEffect(() => {
    if (!open || !email) return undefined;

    let cancelled = false;
    let timer: number | undefined;

    const run = async (background: boolean) => {
      await load(background);
      if (cancelled) return;
      timer = window.setTimeout(() => { void run(true); }, AUTO_REFRESH_INTERVAL_MS);
    };

    void run(false);

    return () => {
      cancelled = true;
      if (timer !== undefined) window.clearTimeout(timer);
    };
  }, [email, load, open]);

  const clearDestinations = useCallback(async () => {
    if (!email || resettingDestinations) return;
    setResettingDestinations(true);
    try {
      const msg = await HttpUtil.post(
        `/panel/api/clients/clearDestinations/${encodeURIComponent(email)}`,
        undefined,
        { silent: true },
      ) as ApiMsg<unknown>;
      if (!msg?.success) {
        throw new Error(msg?.msg || t('pages.clients.destinationResetFailed'));
      }
      message.success(msg.msg || t('pages.clients.destinationResetSuccess'));
      await load();
    } catch (error) {
      message.error(error instanceof Error ? error.message : t('pages.clients.destinationResetFailed'));
    } finally {
      setResettingDestinations(false);
    }
  }, [email, load, resettingDestinations, t]);

  const dateLabel = (ts?: number) => (!ts || ts <= 0 ? '—' : panelDateTime.formatDateTime(ts));
  const daily = useMemo(() => report?.dailyUsage ?? [], [report?.dailyUsage]);
  const allEvents = useMemo(() => visibleClientEvents(report?.events ?? []), [report?.events]);
  const historyEvents = allEvents.filter(isServiceChange);
  const activityEvents = allEvents.filter(event => !isServiceChange(event));
  const hourly = useMemo(() => report?.hourlyUsage ?? [], [report?.hourlyUsage]);
  const timeline = useMemo(() => report?.timelineUsage ?? [], [report?.timelineUsage]);
  const useRollingHours = (report?.hours ?? 0) > 0;
  const labels = useMemo(
    () => useRollingHours
      ? timeline.map((row) => panelDateTime.formatTime(row.bucketStart))
      : daily.map((row) => panelDateTime.formatDayKey(row.day)),
    [daily, timeline, panelDateTime, useRollingHours],
  );
  const up = useMemo(
    () => useRollingHours ? timeline.map((row) => row.up || 0) : daily.map((row) => row.up || 0),
    [daily, timeline, useRollingHours],
  );
  const down = useMemo(
    () => useRollingHours ? timeline.map((row) => row.down || 0) : daily.map((row) => row.down || 0),
    [daily, timeline, useRollingHours],
  );
  const maxHourly = useMemo(() => Math.max(1, ...hourly.map((row) => row.total || row.bytes || 0)), [hourly]);

  const anomalyName = (kind: string) => {
    const key = `pages.clients.anomalyKinds.${kind}`;
    const value = t(key);
    return value === key ? kind : value;
  };
  const eventName = (event: ReportEvent) => {
    if (event.kind === 'client_fields') return event.summary;
    if (event.kind === 'updated') return t('pages.clients.eventKinds.limits_changed');
 if(event.kind === 'ip_limit_decision') return t(`pages.settings.ipBlocking.${event.summary}`, {defaultValue:event.summary});
    const key = `pages.clients.eventKinds.${event.kind}`;
    const value = t(key);
    return value === key ? event.summary : value;
  };

  const chartRangeText = report
    ? report.hours > 0
      ? t('pages.clients.usageChartHours', { hours: report.hours })
      : t('pages.clients.usageChartRange', { days: report.days })
    : '';

  const usagePanel = report ? (
    <div className="client-usage-panel">
      <div className="client-usage-summary">
        <div><span>{t('pages.clients.usageTotal')}</span><strong>{SizeFormatter.sizeFormat(report.totalUsage || 0)}</strong></div>
        <div><span>{t('pages.clients.usageAverageDaily')}</span><strong>{SizeFormatter.sizeFormat(report.averageDaily || 0)}</strong></div>
        <div>
          <span>{t('pages.clients.usagePeakDay')}</span>
          <strong>{report.peakDay ? panelDateTime.formatDayKey(report.peakDay) : '—'}</strong>
          <small>{SizeFormatter.sizeFormat(report.peakDayBytes || 0)}</small>
        </div>
        <div><span>{t('pages.clients.usagePeakMinute')}</span><strong>{SizeFormatter.sizeFormat(report.peakMinuteBytes || 0)}/min</strong></div>
        <div><span>{t('pages.clients.activeMinutes')}</span><strong>{report.activeMinutes.toLocaleString()}</strong></div>
        <div><span>{t('pages.clients.recentIpCount')}</span><strong>{report.recentIpCount}</strong></div>
      </div>

      <div className="client-usage-chart-shell">
        <div className="client-usage-chart-head">
          <div>
            <div className="client-usage-chart-title">{t('pages.clients.usageChart')}</div>
            <div className="client-usage-chart-sub">
              <span>{chartRangeText}</span>
              <bdi dir="ltr">{dateLabel(report.rangeStart || report.firstDataAt)}</bdi>
              <span>—</span>
              <bdi dir="ltr">{dateLabel(report.rangeEnd || report.lastDataAt)}</bdi>
            </div>
          </div>
          <div className="client-usage-legend">
            <span><i style={{ background: token.colorTextTertiary }} />{t('pages.index.upload')} <b>{SizeFormatter.sizeFormat(report.totalUp || 0)}</b></span>
            <span><i style={{ background: token.colorPrimary }} />{t('pages.index.download')} <b>{SizeFormatter.sizeFormat(report.totalDown || 0)}</b></span>
          </div>
        </div>
        <Sparkline
          data={up}
          data2={down}
          labels={labels}
          height={isMobile ? 220 : 310}
          maxPoints={400}
          stroke={token.colorTextTertiary}
          stroke2={token.colorPrimary}
          name1={t('pages.index.upload')}
          name2={t('pages.index.download')}
          valueMax={null}
          showAxes
          showGrid
          showTooltip
          showLegend={false}
          fillOpacity={0.18}
          tickCountX={isMobile ? 4 : Math.min(8, Math.max(5, labels.length))}
          yFormatter={SizeFormatter.sizeFormat}
          tooltipFormatter={SizeFormatter.sizeFormat}
        />
        <div className="client-usage-chart-foot">
          <div><span>{t('pages.clients.latestMinute')}</span><strong>{SizeFormatter.sizeFormat(report.latestMinuteBytes || 0)}/min</strong></div>
          <div><span>{t('pages.clients.activeMinutes')}</span><strong>{report.activeMinutes.toLocaleString()}</strong></div>
          <div><span>{t('lastOnline')}</span><strong>{dateLabel(report.lastOnline)}</strong></div>
        </div>
      </div>

      <div className="client-usage-split">
        <section className="client-usage-detail-card">
          <div className="client-usage-section-title">{t('pages.clients.hourlyPattern')}</div>
          <div className="client-hour-bars">
            {hourly.map((row) => (
              <div className="client-hour-bar-wrap" key={row.hour} title={`${String(row.hour).padStart(2, '0')}:00 — ${SizeFormatter.sizeFormat(row.total || row.bytes || 0)}`}>
                <div className="client-hour-bar" style={{ height: `${Math.max(2, ((row.total || row.bytes || 0) / maxHourly) * 100)}%` }} />
                <span>{String(row.hour).padStart(2, '0')}</span>
              </div>
            ))}
          </div>
        </section>
        <section className="client-usage-detail-card">
          <div className="client-usage-section-title">{t('pages.clients.rangeBreakdown')}</div>
          <div className="client-usage-breakdown">
            <div><span>{t('pages.index.upload')}</span><strong>{SizeFormatter.sizeFormat(report.totalUp || 0)}</strong></div>
            <div><span>{t('pages.index.download')}</span><strong>{SizeFormatter.sizeFormat(report.totalDown || 0)}</strong></div>
            <div><span>{t('pages.clients.peakUsageHour')}</span><strong>{String(report.peakHour).padStart(2, '0')}:00</strong></div>
            <div><span>{t('pages.clients.peakHourUsage')}</span><strong>{SizeFormatter.sizeFormat(report.peakHourBytes || 0)}</strong></div>
          </div>
        </section>
      </div>
    </div>
  ) : null;

  const toggleTracking=async (destinationTracking:boolean)=>{
    if(!email||saving)return;
    setSaving(true);
    try{
      const r=await HttpUtil.post('/panel/api/clients/update/'+encodeURIComponent(email),{destinationTracking},{silent:true,headers:{'Content-Type':'application/json'}});
      if(!r.success){message.error(r.msg||t('somethingWentWrong'));return}
      void queryClient.invalidateQueries({queryKey:keys.clients.root()});
      await load(true);
    }finally{setSaving(false)}
  };
  const total=(r?:Rate)=>r?r[0]+r[1]:0;
  const speed=(r?:Rate)=>live?.state==='ready' ? <bdi dir="ltr" className="dst-rate">
    <span>↓ {SizeFormatter.sizeFormat(Math.round(r?.[1]||0))}/s</span>
    <span>↑ {SizeFormatter.sizeFormat(Math.round(r?.[0]||0))}/s</span>
  </bdi>:null;
  const groups=new Map<string,DestinationItem[]>();
  const seen=new Set<string>();
  const addSite=(d:DestinationItem)=>{
    const q=query.trim().toLowerCase();
    if(q&&![d.service,d.key,d.owner].some(x=>x?.toLowerCase().includes(q)))return;
    if(!groups.has(d.service))groups.set(d.service,[]);
    groups.get(d.service)!.push(d);
  };
  for(const d of report?.destinations||[]){seen.add(d.key);addSite(d)}
  for(const [key,service] of Object.entries(live?.labels||{})){
    if(!seen.has(key))addSite({key,service,domain:key.slice(key.indexOf(':')+1),confidence:'',connections:0,firstSeen:0,lastSeen:0,active:true});
  }
  const tabItems = report ? [
    { key: 'usage', label: <span><AreaChartOutlined /> {t('pages.clients.usageTab')}</span>, children: usagePanel },
    {
      key: 'ips', label: <span><GlobalOutlined /> {t('pages.clients.recentIps')}</span>, children: (
        <div className="client-usage-list">
          {report.recentIps.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> : report.recentIps.map((ip) => (
            <div className="client-usage-list-row" key={ip.id}>
              <div><strong className="client-usage-mono">{ip.ip}</strong><small>{t('pages.clients.firstSeen')}: {dateLabel(ip.firstSeen)}</small></div>
              <div><span>{t('pages.clients.seenCount')}: {ip.seenCount}</span><small>{t('pages.clients.lastSeen')}: {dateLabel(ip.lastSeen)}</small></div>
            </div>
          ))}
        </div>
      ),
    },
    {
      key: 'apps', label: <span><AppstoreOutlined /> {t('pages.clients.appsAndOs')}</span>, children: (
        <div className="client-usage-list">
          {report.apps.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> : report.apps.map((app) => (
            <div className="client-usage-list-row" key={app.id}>
              <div><strong>{app.appName}{app.version ? ` ${app.version}` : ''}</strong><small>{app.userAgent || '—'}</small></div>
              <div><Tag>{app.os || t('unknown')}</Tag><small>{dateLabel(app.lastSeen)}</small></div>
            </div>
          ))}
        </div>
      ),
    },
    {
      key: 'hosts', label: <span><GlobalOutlined /> {t('pages.clients.connectedInbounds')}</span>, children: (
        <div className="client-usage-list">
          {report.connectedInbounds.length === 0 ? (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('pages.clients.noConnectedInbounds')} />
          ) : report.connectedInbounds.map((inbound) => (
            <div className="client-usage-list-row" key={inbound.id}>
              <div>
                <strong>{inbound.remark || `Inbound #${inbound.id}`}</strong>
                <small className="client-usage-mono">{inbound.tag || `Inbound #${inbound.id}`}</small>
                <small>{t('pages.clients.lastSeen')}: {dateLabel(inbound.lastSeen || 0)}</small>
              </div>
              <div>
                <Tag color={inbound.online ? 'green' : undefined}>{inbound.online ? t('online') : t('offline')}</Tag>
                <small>{(inbound.protocol || '—').toUpperCase()}{inbound.port ? ` · :${inbound.port}` : ''}</small>
                {(() => {
                  const speed = inboundSpeeds[inbound.tag];
                  const fresh = speed && Date.now() - speed.seenAt <= 2 * TRAFFIC_POLL_INTERVAL_S * 1000;
                  const up = fresh ? speed.up : 0;
                  const down = fresh ? speed.down : 0;
                  return (
                    <small className="client-usage-mono">
                      ↑ {SizeFormatter.speedFormat(up)} · ↓ {SizeFormatter.speedFormat(down)} · Σ {SizeFormatter.speedFormat(up + down)}
                    </small>
                  );
                })()}
              </div>
            </div>
          ))}
        </div>
      ),
    },
    {
      key: 'destinations', label: <span><GlobalOutlined /> {t('pages.clients.destinationsTab')}</span>, children: (
        <div className="client-destination-panel">
          <div className="client-destination-toolbar">
            <Tooltip title={t('pages.clients.destinationTrackingDesc')}><label className="dst-toggle"><Switch checked={!!tracking} loading={saving} onChange={toggleTracking}/>{t('pages.clients.destinationTracking')}</label></Tooltip>
            <Input size="small" allowClear value={query} onChange={e=>setQuery(e.target.value)} placeholder={t('search')} />
            <Popconfirm
              title={t('pages.clients.destinationResetConfirmTitle')}
              description={t('pages.clients.destinationResetConfirmDesc')}
              okText={t('confirm')}
              cancelText={t('cancel')}
              okButtonProps={{ danger: true, loading: resettingDestinations }}
              onConfirm={clearDestinations}
            >
              <Button
                danger
                size="small"
                icon={<DeleteOutlined />}
                loading={resettingDestinations}
                disabled={report.destinations.length === 0}
              >
                {t('pages.clients.destinationReset')}
              </Button>
            </Popconfirm>
          </div>
          {tracking && <small className="dst-note">{t('pages.clients.'+(!live||live.state==='warming'?'ratesWarming':live.state!=='ready'?'ratesMissing':live.limited?'ratesLimited':'ratesNote'))}</small>}
          {!tracking || !groups.size ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t(tracking?'pages.clients.destinationTrackingEmpty':'pages.clients.destinationTrackingDisabled')}/> :
            <div className="dst-groups">
            {[...groups].sort(([a],[b])=>total(live?.services?.[b])-total(live?.services?.[a])).map(([name,items])=>{
              const rate=live?.services?.[name];
              const last=Math.max(...items.map(d=>d.lastSeen));
              return <details key={name} className="dst-group">
                <summary>
                  <div><strong>{total(rate)>0 && <i className="client-destination-live-dot"/>} {name}</strong>
                    <small>{items.length} {t('pages.clients.destinationCount')} · {items.reduce((n,d)=>n+d.connections,0)} {t('pages.clients.destinationConnections')}</small>
                  </div>
                  <div>{speed(rate)}<small><bdi dir="ltr">{dateLabel(last)}</bdi></small></div>
                  <span aria-hidden>⌄</span>
                </summary>
                {items.sort((a,b)=>total(live?.sites?.[b.key])-total(live?.sites?.[a.key])).map(d=>
                  <div key={d.key} className="dst-site">
                    <div><bdi dir="ltr">{d.domain||d.ip}{d.port?':'+d.port:''}</bdi>
                    <small>{d.protocol?.toUpperCase()} {d.connections||'—'} {t('pages.clients.destinationConnections')} · {d.owner} {d.confidence && t('pages.clients.'+(d.confidence==='domain'?'destinationConfidenceDomain':d.confidence==='network'?'destinationConfidenceNetwork':'destinationConfidenceIp'))}</small></div>
                    <div>{speed(live?.sites?.[d.key])}<small><bdi dir="ltr">{dateLabel(d.lastSeen)}</bdi></small></div>
                  </div>)}
              </details>
            })}
            </div>}
        </div>
      ),
    },
    {
      key: 'anomalies', label: <span><AlertOutlined /> {t('pages.clients.anomalyHistory')}</span>, children: (
        <div className="client-usage-list">
          {report.anomalies.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> : report.anomalies.map((item) => (
            <div className="client-usage-list-row" key={item.id}>
              <div><strong>{anomalyName(item.kind)}</strong><small>{item.details || item.action}</small></div>
              <div><Tag color={item.status === 'resolved' ? 'green' : item.status === 'acted' ? 'red' : 'orange'}>{item.status}</Tag><small>{dateLabel(item.createdAt)}</small></div>
            </div>
          ))}
        </div>
      ),
    },
    {
      key: 'history', label: <span><HistoryOutlined /> {t('pages.clients.changeHistory')}</span>, children: (
        <div className="client-usage-list">
          <small dir="auto">{t('pages.clients.historyDetails.hint')}</small>
          {historyEvents.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> : historyEvents.map((event) => (
            <div className="client-usage-list-row" key={event.id}>
              <div><strong dir="auto">{eventName(event)}</strong>{event.kind !== 'ip_limit_decision' && <ClientHistoryDetails details={event.details} summary={['attached','detached'].includes(event.kind) ? eventName(event) : event.summary} formatDateTime={panelDateTime.formatDateTime} recordedAt={event.createdAt} />}</div>
              <div><Tag>{eventName(event)}</Tag><small><bdi dir="ltr">{dateLabel(event.createdAt)}</bdi></small></div>
            </div>
          ))}
        </div>
      ),
    },
    {
      key: 'activity', label: <span><HistoryOutlined /> {t('pages.clients.otherActivity', { defaultValue: 'IP and other activity' })}</span>, children: (
        <div className="client-usage-list">
          <small dir="auto">{t('pages.clients.historyDetails.hint')}</small>
          {activityEvents.length === 0 ? <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} /> : activityEvents.map((event) => (
            <div className="client-usage-list-row" key={event.id}>
              <div><strong dir="auto">{eventName(event)}</strong>{event.kind !== 'ip_limit_decision' && <ClientHistoryDetails details={event.details} summary={['attached','detached'].includes(event.kind) ? eventName(event) : event.summary} formatDateTime={panelDateTime.formatDateTime} recordedAt={event.createdAt} />}</div>
              <div><Tag>{eventName(event)}</Tag><small><bdi dir="ltr">{dateLabel(event.createdAt)}</bdi></small></div>
            </div>
          ))}
        </div>
      ),
    },
  ] : [];

  const editClient = useCallback(() => {
    if (!email || !onEdit) return;
    onClose();
    void onEdit(email);
  }, [email, onClose, onEdit]);

  return (
    <Modal
      open={open}
      footer={null}
      width={isMobile ? '96vw' : 1120}
      onCancel={onClose}
      destroyOnHidden
      title={(
        <div className="client-usage-modal-title">
          <div className="client-usage-modal-heading">
            <AreaChartOutlined />
            <span>{t('pages.clients.usageDetails')} {email ? `— ${email}` : ''}</span>
            {email && onEdit ? (
              <Tooltip title={t('edit')}>
                <Button
                  type="text"
                  size="small"
                  className="client-usage-edit"
                  icon={<EditOutlined />}
                  aria-label={t('edit')}
                  onClick={editClient}
                />
              </Tooltip>
            ) : null}
          </div>
          <Select<RangeValue>
            value={range}
            size="small"
            className="client-usage-range"
            options={RANGE_OPTIONS}
            onChange={setRange}
          />
        </div>
      )}
    >
      <Spin spinning={loading}>
        {!loading && !report ? (
          <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('pages.clients.noReportData')} />
        ) : report ? (
          <Tabs activeKey={activeTab} onChange={setActiveTab} items={tabItems} className="client-usage-tabs" />
        ) : <div className="client-usage-loading-placeholder" />}
      </Spin>
    </Modal>
  );
}
