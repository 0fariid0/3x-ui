import { useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Button,
  Checkbox,
  Empty,
  Input,
  InputNumber,
  Modal,
  Pagination,
  Select,
  Space,
  Spin,
  Tag,
  theme,
} from 'antd';
import { GiftOutlined, PushpinFilled, UndoOutlined } from '@ant-design/icons';
import { HttpUtil } from '@/utils';

const API = '/panel/api/clients/trafficGifts';
const GB = 2 ** 30;
const fmt = (n: number) => n.toLocaleString('fa-IR', { maximumFractionDigits: 3 });
const date = (n: number) =>
  new Date(n).toLocaleString('fa-IR', {
    timeZone: 'Asia/Tehran',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
type Row = {
  id: number;
  born: number;
  email: string;
  pinned: boolean;
  unavailable: boolean;
  total: number;
  used: number;
  expiry: number;
  enabled: boolean;
  team: string;
};
type Gift = {
  id: string;
  issued: number;
  expires: number;
  amount: number;
  days?:number;
  recipients: number;
  reverted: boolean;
};
type Data = { rows: Row[]; history: Gift[]; token: string; now: number };
type Props = { initial: string[]; close: () => void; advanced?: () => void; refresh?: () => Promise<void> };
const line = { display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'center' } as const;

export default function TrafficGifts({ initial, close, advanced, refresh }: Props) {
  const { token } = theme.useToken();
  const [data, setData] = useState<Data>();
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [chosen, setChosen] = useState(new Set<number>());
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const [sort, setSort] = useState('name');
  const [page, setPage] = useState(1);
  const [days,setDays]=useState(false);
  const [gb, setGB] = useState<number | null>(null);
  const [review, setReview] = useState<Gift | 'send'>();
  const [history, setHistory] = useState(false);
  const [notice, setNotice] = useState('');
  const [initialNames] = useState(() => new Set(initial));

  useEffect(() => {
    let live = true;
    HttpUtil.get<Data>(API)
      .then((msg) => {
        if (!live || !msg.success || !msg.obj) return;
        const rows = msg.obj.rows ?? [];
        setData({ ...msg.obj, rows, history: msg.obj.history ?? [] });
        setChosen(
          new Set(
            rows.filter((r) => !r.unavailable && r.total > 0 && initialNames.has(r.email)).map((r) => r.id),
          ),
        );
      })
      .finally(() => {
        if (live) setLoading(false);
      });
    return () => {
      live = false;
    };
  }, [initialNames]);

  const allowed=(r:Row)=>!r.unavailable && (days?r.expiry!==0:r.total>0);
  const eligible=data?.rows.filter(allowed)??[];
  const targets = eligible.filter((r) => chosen.has(r.id));
  const active = (r: Row) => r.enabled && (r.expiry <= 0 || r.expiry > (data?.now ?? 0)) && (!r.total||r.used < r.total);
  const visible = useMemo(() => {
    const key = query.trim().toLowerCase();
    const value = (r: Row) =>
      sort === 'left'
        ? r.total - r.used
        : sort === 'expiry'
          ? r.expiry > 0
            ? r.expiry
            : Infinity
          : sort === 'new'
            ? -r.born
            : sort === 'name'
              ? 0
              : sort === 'high'
                ? -r.total
                : r.total;
    return (data?.rows ?? [])
      .filter(
        (r) =>
          (r.email + ' ' + r.team).toLowerCase().includes(key) &&
          (filter === 'all' ||
            (filter === 'yes' ? chosen.has(r.id) : filter === 'no' ? !chosen.has(r.id) : r.pinned)),
      )
      .sort(
        (a, b) =>
          Number(b.pinned) - Number(a.pinned) ||
          value(a) - value(b) ||
          a.email.localeCompare(b.email, 'fa', { numeric: true }),
      );
  }, [data, chosen, query, filter, sort]);
  const current = Math.min(page, Math.max(1, Math.ceil(visible.length / 20)));
  const amount = days ? 0 : Math.round((gb ?? 0)*GB);
  const delta=gb??0;
  const unsafe=targets.filter(r=>days?r.expiry<0 && -r.expiry+delta*86400000<=0:r.total+amount<=0);
  const depleted=targets.filter(r=>days?r.expiry>0 && r.expiry+delta*86400000<=(data?.now??0):r.total+amount<=r.used);
  const summary=fmt(targets.length)+' گیرنده • '+(delta<0?'کاهش ':'افزایش ')+fmt(Math.abs(delta))+(days?' روز':' گیگ')+' برای هر نفر';
  const describe=(h:Gift)=>fmt(h.days||h.amount/GB)+(h.days?' روز':' گیگ');
  function select(rows: Row[]) {
    setChosen(new Set(rows.map((r) => r.id)));
    setPage(1);
    setQuery('');
    setFilter('all');
  }
  async function submit() {
    if (!data || !review || busy) return;
    setBusy(true);
    try {
      const body =
        review === 'send'
          ? {
              id: data.token,
              amount,days:days?delta:0,
              targets: targets.map(({ id, email, total, born,expiry }) => ({ id, email, total, born,expiry })),
            }
          : { id: review.id, undo: true };
      const msg = await HttpUtil.post<{ changed: number; skipped: string[] }>(API, body, {
        headers: { 'Content-Type': 'application/json' },
      });
      setReview(undefined);
      if (!msg.success || !msg.obj) {
        setNotice('نتیجه تأیید نشد. قبل از تلاش دوباره، سوابق را بررسی کنید.');
      } else {
        const { changed, skipped } = msg.obj;
        setNotice(
          (review === 'send' ? 'هدیه ثبت شد' : 'هدیه برگشت خورد') +
            ' • ' +
            fmt(changed) +
            ' کانفیگ' +
            (skipped?.length ? ' | تغییر کرده یا حذف شده و رد شد • ' + skipped.join('، ') : ''),
        );
      }
      setHistory(true);
      select([]);
      setGB(null);
      setData(undefined);
      const next = await HttpUtil.get<Data>(API);
      if (next.success && next.obj)
        setData({ ...next.obj, rows: next.obj.rows ?? [], history: next.obj.history ?? [] });
      void refresh?.();
    } finally {
      setBusy(false);
    }
  }
  return (
    <Modal
      open
      width={760}
      title={
        <Space>
          <GiftOutlined />
          هدیه و اصلاح حجم و زمان
        </Space>
      }
      footer={null}
      onCancel={() => !busy && close()}
      closable={!busy}
      maskClosable={false}
    >
      <div dir="rtl" style={{ display: 'grid', gap: 12, minWidth: 0 }}>
        <div style={line}>
          <Button type={!history ? 'primary' : 'default'} onClick={() => setHistory(false)}>
            گیرنده‌ها
          </Button>
          <Button
            type={history ? 'primary' : 'default'}
            icon={<UndoOutlined />}
            onClick={() => setHistory(true)}
          >
            سوابق و برگشت
          </Button>
          {advanced && (
            <Button type="text" onClick={advanced} disabled={busy}>
              تنظیم دستی روز، حجم و Flow
            </Button>
          )}
        </div>
        {notice && (
          <Alert
            type="info"
            showIcon
            title={notice}
            style={{ overflowWrap: 'anywhere', maxHeight: 130, overflow: 'auto' }}
          />
        )}
        {loading || busy ? (
          <Spin />
        ) : !data ? (
          <Alert type="error" title="دریافت اطلاعات ناموفق بود. پنجره را دوباره باز کنید." />
        ) : history ? (
          <>
            <Alert
              type="info"
              title="تا ۶ ساعت بعد از ثبت، هر هدیه یک بار قابل برگشت است. ساعت‌ها به وقت ایران هستند."
            />
            {!data.history.length && <Empty description="در ۶ ساعت گذشته هدیه‌ای ثبت نشده است" />}
            {data.history.map((h) => (
              <div
                key={h.id}
                style={{ ...line, padding: 12, background: token.colorFillQuaternary, borderRadius: 12 }}
              >
                <div style={{ flex: 1 }}>
                  <strong>
                    {fmt(h.recipients)} کانفیگ × {describe(h)}
                  </strong>
                  <br />
                  {date(h.issued)} • مهلت تا {date(h.expires)}
                </div>
                {h.reverted ? (
                  <Tag>برگشت ثبت شد</Tag>
                ) : (
                  <Button danger icon={<UndoOutlined />} onClick={() => setReview(h)}>
                    برگشت هدیه
                  </Button>
                )}
              </div>
            ))}
          </>
        ) : (
          <>
            <div style={{ ...line, background: token.colorPrimaryBg, borderRadius: 12, padding: 12 }}>
              <Select value={days?'days':'gb'} style={{width:138}} options={[{value:'gb',label:'حجم (گیگ)'},{value:'days',label:'زمان (روز)'}]} onChange={v=>{const time=v==='days';setDays(time);setGB(null);select(data.rows.filter(r=>!r.unavailable && (time?r.expiry!==0:r.total>0) && (chosen.has(r.id)||initialNames.has(r.email))));}}/>
              <InputNumber
                dir="ltr" min={-10000}
                max={10000}
                precision={days?0:3}
                value={gb}
                onChange={setGB}
                placeholder="مقدار"
              />
              {[-10,-5,-1,1,5,10,30,50].map((n) => (
                <Button key={n} type={gb === n ? 'primary' : 'default'} onClick={() => setGB(n)}>
                  <bdi dir="ltr">{n>0?"+":""}{n}</bdi>
                </Button>
              ))}
            </div>
            <div style={line}>
              <Button onClick={() => select(eligible)}>انتخاب همه کانفیگ‌ها</Button>
              <Button onClick={() => select(eligible.filter(active))}>فقط فعال‌ها</Button>
              <Button type="text" onClick={() => select([])}>
                لغو انتخاب همه
              </Button>
              <Tag>{fmt(data.rows.filter((r) => days?!r.expiry:r.total<=0).length)} نامحدود خارج از هدیه</Tag>
              {data.rows.some((r) => r.unavailable && r.total > 0) && (
                <Tag color="warning">
                  {fmt(data.rows.filter((r) => r.unavailable && r.total > 0).length)} مورد نیازمند بررسی
                </Tag>
              )}
            </div>
            <div style={line}>
              <Input
                allowClear
                style={{ flex: '1 1 175px' }}
                placeholder="جست‌وجوی نام یا گروه"
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value);
                  setPage(1);
                }}
              />
              <Select
                value={filter}
                style={{ width: 145 }}
                onChange={(v) => {
                  setFilter(v);
                  setPage(1);
                }}
                options={['همه', 'انتخاب‌شده‌ها', 'انتخاب‌نشده‌ها', 'پین‌شده‌ها'].map((label, i) => ({
                  label,
                  value: ['all', 'yes', 'no', 'pin'][i],
                }))}
              />
              <Select
                value={sort}
                style={{ width: 150 }}
                onChange={(v) => {
                  setSort(v);
                  setPage(1);
                }}
                options={[
                  'نام',
                  'کمترین حجم',
                  'بیشترین حجم',
                  'کمترین مانده',
                  'نزدیک‌ترین انقضا',
                  'جدیدترین',
                ].map((label, i) => ({ label, value: ['name', 'low', 'high', 'left', 'expiry', 'new'][i] }))}
              />
            </div>
            <small>
              پین‌ها همیشه بالای فهرست‌اند. با برداشتن تیک، فقط هدیه حذف می‌شود. جست‌وجو انتخاب‌ها را تغییر
              نمی‌دهد.
            </small>
            <div
              style={{
                maxHeight: '34vh',
                overflowY: 'auto',
                border: '1px solid ' + token.colorBorderSecondary,
                borderRadius: 10,
              }}
              key={current}
            >
              {!visible.length && <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="موردی پیدا نشد" />}
              {visible.slice((current - 1) * 20, current * 20).map((r) => (
                <Checkbox
                  key={r.id}
                  disabled={!allowed(r)}
                  checked={chosen.has(r.id)}
                  onChange={(e) => {
                    const next = new Set(chosen);
                    if (e.target.checked) next.add(r.id);
                    else next.delete(r.id);
                    setChosen(next);
                  }}
                  style={{
                    display: 'flex',
                    padding: '8px 12px',
                    borderBottom: '1px solid ' + token.colorBorderSecondary,
                    background: chosen.has(r.id) ? token.colorPrimaryBg : undefined,
                  }}
                >
                  {r.pinned && <PushpinFilled style={{ color: token.colorWarning }} />}{' '}
                  <bdi style={{ overflowWrap: 'anywhere' }}>{r.email}</bdi> {r.team && <Tag>{r.team}</Tag>}
                  <br />
                  <small>
                    {r.total <= 0
                      ? 'حجم نامحدود'
                      : r.unavailable
                        ? 'نیاز به بررسی اتصال یا حجم'
                        : fmt(Math.max(0, r.total - r.used) / GB) +
                          ' از ' +
                          fmt(r.total / GB) +
                          ' گیگ باقی مانده • ' +
                          (active(r) ? 'فعال' : 'غیرفعال یا تمام‌شده')}{' '}
                    {r.expiry > 0 && ' • ' + date(r.expiry)}
                  </small>
                </Checkbox>
              ))}
            </div>
            <Pagination
              simple
              hideOnSinglePage
              current={current}
              pageSize={20}
              total={visible.length}
              onChange={setPage}
              showSizeChanger={false}
            />
            <strong>{summary}</strong>
            {!!unsafe.length && <Alert type="error" title={fmt(unsafe.length)+' مورد به صفر یا کمتر می‌رسد؛ مقدار را تغییر دهید یا این افراد را بردارید.'}/>}
            {delta<0 && !!depleted.length && <Alert type="warning" title={fmt(depleted.length)+' حساب پس از کاهش به حد مصرف یا تاریخ انقضا می‌رسند.'}/>}
            <Button
              type="primary"
              size="large"
              disabled={!targets.length || !delta || !!unsafe.length || Math.abs(delta)>10000}
              onClick={() => setReview('send')}
            >
              بررسی و تأیید هدیه
            </Button>
          </>
        )}
      </div>
      <Modal
        open={!!review}
        title={review === 'send' ? 'تأیید هدیه' : 'بازگردانی هدیه'}
        confirmLoading={busy}
        onOk={submit}
        onCancel={() => !busy && setReview(undefined)}
        cancelText="بازگشت"
        okText={review === 'send' ? 'ثبت هدیه' : 'تأیید برگشت'}
        okButtonProps={{ danger: review !== 'send'||delta<0 }}
      >
        {review === 'send' ? (
          <>
            <strong>{summary}</strong>
            {!!unsafe.length && <Alert type="error" title={fmt(unsafe.length)+' مورد به صفر یا کمتر می‌رسد؛ مقدار را تغییر دهید یا این افراد را بردارید.'}/>}
            {delta<0 && !!depleted.length && <Alert type="warning" title={fmt(depleted.length)+' حساب پس از کاهش به حد مصرف یا تاریخ انقضا می‌رسند.'}/>}
            <p>
              از این تعداد {fmt(targets.filter((r) => !active(r)).length)} کانفیگ غیرفعال یا تمام‌شده است. فقط
              {days?'تاریخ انقضا یا مدت شروع تأخیری':'سقف حجم'} تغییر می‌کند. مصرف صفر نمی‌شود. مهلت برگشت ۶ ساعت است.
            </p>
          </>
        ) : (
          review && (
            <p>
              هدیه {describe(review)} برای {fmt(review.recipients)} کانفیگ در {date(review.issued)}{' '}
              برگردد؟ مصرف پاک نمی‌شود. کانفیگ‌هایی که مقدارشان تغییر کرده رد می‌شوند. اگر مصرف به سقف قبلی
              رسیده باشد، دسترسی ممکن است قطع شود.
            </p>
          )
        )}
      </Modal>
    </Modal>
  );
}
