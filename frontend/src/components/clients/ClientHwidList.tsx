import { Button, Modal, Popconfirm, Tag, Typography } from 'antd';
import { DeleteOutlined, ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { ClientHwidInfo } from '@/lib/clients/hwid-log';

interface ClientHwidListModalProps {
  open: boolean;
  email?: string;
  zIndex?: number;
  hwids: ClientHwidInfo[];
  limitHwid?: number;
  loading: boolean;
  error: boolean;
  hasSub: boolean;
  clearing: boolean;
  deletingId: number | null;
  formatDate: (ts: number) => string;
  onRefresh: () => void;
  onClearAll: () => void;
  onDelete: (id: number) => void;
  onClose: () => void;
}

// The single place the HWID device list is rendered — the edit form and the
// info card share it so date format and row layout can't drift apart again.
export default function ClientHwidListModal({
  open,
  email,
  zIndex,
  hwids,
  limitHwid = 0,
  loading, error, hasSub,
  clearing,
  deletingId,
  formatDate,
  onRefresh,
  onClearAll,
  onDelete,
  onClose,
}: ClientHwidListModalProps) {
  const { t, i18n } = useTranslation();
  const fa = i18n.language.startsWith('fa');
  const used = hwids.filter(row => !row.observed).length;
  const remaining = limitHwid > 0 ? Math.max(limitHwid - used, 0) : null;

  return (
    <Modal
      open={open}
      title={`${t('pages.clients.hwidLog')}${email ? ` — ${email}` : ''}`}
      width={520}
      zIndex={zIndex}
      onCancel={onClose}
      footer={[
        <Button key="refresh" icon={<ReloadOutlined />} loading={loading} onClick={onRefresh}>
          {t('refresh')}
        </Button>,
        <Popconfirm
          key="clear"
          title={t('pages.clients.clearHwidsConfirm')}
          onConfirm={onClearAll}
          okType="danger"
          okText={t('delete')}
          cancelText={t('cancel')}
        >
          <Button danger loading={clearing} disabled={error || loading || hwids.length === 0 || deletingId !== null}>
            {t('pages.clients.clearAll')}
          </Button>
        </Popconfirm>,
        <Button key="close" type="primary" onClick={onClose}>
          {t('close')}
        </Button>,
      ]}
    >
      {error ? <Tag color="red">{fa ? 'دریافت دستگاه‌ها ناموفق بود؛ تازه‌سازی کنید.' : 'Device list unavailable. Refresh to retry.'}</Tag>
        : loading ? <Tag>…</Tag>
        : !hasSub ? <Tag color="orange">{fa ? 'شناسه اشتراک تنظیم نشده است' : 'Missing subscription ID'}</Tag>
        : <>
      <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', marginBottom: 12 }}>
        <Tag>{t('pages.clients.limitHwid')}: {limitHwid > 0 ? limitHwid : '∞'}</Tag>
        <Tag color="blue">{t('pages.clients.hwidLog')}: {hwids.length}</Tag>
        {limitHwid > 0 && <Tag color="cyan">{fa ? 'اشغال‌شده' : 'Used'}: {used}</Tag>}
        <Tag color={remaining === 0 ? 'red' : 'green'}>
          {t('pages.clients.remaining')}: {remaining ?? '∞'}
        </Tag>
      </div>
      <Typography.Paragraph type="secondary" style={{ fontSize: 12 }}>
        {fa ? 'فقط برنامه‌ای که موقع به‌روزرسانی اشتراک X-HWID بفرستد اینجا ثبت می‌شود. اتصال مستقیم یا بازدید صفحه کافی نیست.' : 'Only subscription updates with X-HWID identify devices. Direct connections and page views do not.'}
        {' '}{fa ? 'در حالت نامحدود ۳۲ شناسهٔ اخیر برای نمایش نگه داشته می‌شود و سهمیه نمی‌گیرد.' : 'Up to 32 recent observations do not reserve slots.'}
      </Typography.Paragraph>
      {hwids.length > 0 ? (
        <div style={{ maxHeight: 360, overflowY: 'auto' }}>
          {hwids.map((entry) => (
            <div
              key={entry.id}
              style={{
                display: 'flex',
                alignItems: 'flex-start',
                gap: 8,
                borderBottom: '1px solid var(--ant-color-border-secondary)',
                padding: '8px 0',
              }}
            >
              <div style={{ flex: 1, minWidth: 0 }}>
                {entry.observed && <Tag color="blue">{fa ? 'بدون سهمیه' : 'Observed'}</Tag>}
                <Typography.Text strong style={{ overflowWrap: 'anywhere' }}>
                  {entry.deviceModel || entry.userAgent || t('pages.clients.hwidDevice')}
                </Typography.Text>
                <br />
                <Typography.Text type="secondary">
                  {[entry.deviceOs, entry.osVersion].filter(Boolean).join(' ')}
                </Typography.Text>
                <br />
                <Typography.Text type="secondary">
                  {t('pages.clients.firstSeen')}: {formatDate(entry.firstSeen)}
                </Typography.Text>
                <br />
                <Typography.Text type="secondary">
                  {t('pages.clients.lastSeen')}: {formatDate(entry.lastSeen)}
                </Typography.Text>
                {entry.userAgent && (
                  <>
                    <br />
                    <Typography.Text type="secondary" style={{ wordBreak: 'break-all' }}>
                      {entry.userAgent}
                    </Typography.Text>
                  </>
                )}
                {entry.fingerprint && (
                  <>
                    <br />
                    <Typography.Text type="secondary" code>
                      {t('pages.clients.hwidFingerprint')}: <bdi dir="ltr">{entry.fingerprint}</bdi>
                    </Typography.Text>
                  </>
                )}
              </div>
              <Popconfirm
                title={t('pages.clients.deleteHwidConfirm')}
                onConfirm={() => onDelete(entry.id)}
                okType="danger"
                okText={t('delete')}
                cancelText={t('cancel')}
              >
                <Button
                  danger
                  type="text"
                  size="small"
                  aria-label={t('pages.clients.deleteHwid')}
                  icon={<DeleteOutlined />}
                  disabled={clearing || deletingId !== null} loading={deletingId === entry.id}
                />
              </Popconfirm>
            </div>
          ))}
        </div>
      ) : (
        <Tag>{t('pages.clients.noHwids')}</Tag>
      )}
      </>}
    </Modal>
  );
}
