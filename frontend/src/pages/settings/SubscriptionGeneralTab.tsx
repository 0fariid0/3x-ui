import { Alert, Button, Input, InputNumber, Select, Switch, Tabs, Tag } from 'antd';
import { BranchesOutlined, CompassOutlined, IdcardOutlined, InfoCircleOutlined, NodeIndexOutlined, SafetyCertificateOutlined, SettingOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';
import type { AllSetting } from '@/models/setting';
import { onNumber } from '@/utils/onNumber';
import { DefaultSettingTag, SettingListItem } from '@/components/ui';
import { RemarkTemplateField } from '@/components/form';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { catTabLabel } from './catTabLabel';
import { sanitizePath, normalizePath } from './uriPath';

interface SubscriptionGeneralTabProps {
  allSetting: AllSetting;
  updateSetting: (patch: Partial<AllSetting>) => void;
}

const isRemoteRoutingSource = (value: string) => /^https:\/\/\S+$/i.test(value.trim());

const remoteSourceBadge = (value: string) => (
  isRemoteRoutingSource(value) ? <Tag color="blue">HTTPS URL</Tag> : undefined
);

export default function SubscriptionGeneralTab({ allSetting, updateSetting }: SubscriptionGeneralTabProps) {
  const { t, i18n } = useTranslation();
  const fa = i18n.language.startsWith('fa');
  const navigate = useNavigate();
  const { isMobile } = useMediaQuery();

  return (
    <Tabs defaultActiveKey="1" items={[
      {
        key: '1',
        label: catTabLabel(<SettingOutlined />, t('pages.settings.panelSettings'), isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subEnable')} description={t('pages.settings.subEnableDesc')}>
              <Switch checked={allSetting.subEnable} onChange={(v) => updateSetting({ subEnable: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={fa?'شناسهٔ برنامه برای دریافت ساب خارجی':'External subscription User-Agent'}>
              <Input maxLength={256} placeholder="v2rayNG/1.8.5" value={allSetting.subExternalUserAgent} onChange={e=>updateSetting({subExternalUserAgent:e.target.value})}/>
            </SettingListItem>
            <SettingListItem paddings="small" title={fa?'محدودیت درخواست ساب':'Subscription request limit'} description={fa?'تعداد درخواست مجاز هر IP در دقیقه. اگر چند کاربر پشت یک IP هستند، سقف را بالاتر بگذارید.':'Requests per minute per IP. Allow for users sharing an IP.'}>
              <div style={{display:'flex',gap:12,alignItems:'center',flexWrap:'wrap'}}>
                <Switch checked={allSetting.subRateLimitEnable} onChange={subRateLimitEnable=>updateSetting({subRateLimitEnable})}/>
                {allSetting.subRateLimitEnable && <InputNumber min={1} max={1000} precision={0} value={allSetting.subRateLimit||60} onChange={v=>updateSetting({subRateLimit:v||60})}/>}
              </div>
            </SettingListItem>
            <SettingListItem paddings="small" title={fa ? 'نمایش آخرین روز اعتبار ماهانه' : 'Show last valid day'} description={fa ? 'برای تمدید ساعت صفر روز اول ماه، در هدر ساب آخرین ثانیهٔ ماه قبل نمایش داده می‌شود. زمان قطع تغییر نمی‌کند.' : 'Show the previous second for first-of-month midnight renewals. Does not change actual expiry.'}>
              <Switch checked={allSetting.subCalendarExpireInclusive} onChange={(v) => updateSetting({ subCalendarExpireInclusive: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={fa ? 'نمایش علت رد دستگاه در ساب' : 'HWID rejection profile'} description={fa ? 'اگر دستگاه مجاز نباشد، به‌جای خطای ۴۰۴ یک پروفایل غیرقابل اتصال می‌فرستد که ممکن است جایگزین لیست قبلی شود.' : 'Replace rejected subscriptions with an unusable status profile instead of HTTP 404. Apps may replace saved nodes.'}>
              <Switch checked={allSetting.subHwidRejectWithConfig} onChange={(v) => updateSetting({ subHwidRejectWithConfig: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subJsonEnableTitle')} description={t('pages.settings.subJsonEnable')}>
              <Switch checked={allSetting.subJsonEnable} onChange={(v) => updateSetting({ subJsonEnable: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subClashEnableTitle')}>
              <Switch checked={allSetting.subClashEnable} onChange={(v) => updateSetting({ subClashEnable: v })} />
            </SettingListItem>
            {(allSetting.subJsonEnable || allSetting.subClashEnable) && (
              <Alert
                type="info"
                showIcon
                style={{ margin: '12px 20px' }}
                title={t('pages.settings.subFormatsTipTitle')}
                description={t('pages.settings.subFormatsTipDesc')}
                action={(
                  <Button size="small" onClick={() => navigate('/settings#subscription-formats')}>
                    {t('pages.settings.subFormatsTipAction')}
                  </Button>
                )}
              />
            )}
            <SettingListItem paddings="small" title={t('pages.settings.subListen')} description={t('pages.settings.subListenDesc')}>
              <Input value={allSetting.subListen} onChange={(e) => updateSetting({ subListen: e.target.value })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subDomain')} description={t('pages.settings.subDomainDesc')}>
              <Input value={allSetting.subDomain} onChange={(e) => updateSetting({ subDomain: e.target.value })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subPort')} badge={<DefaultSettingTag settingKey="subPort" value={allSetting.subPort} />} description={t('pages.settings.subPortDesc')}>
              <InputNumber value={allSetting.subPort} min={1} max={65535} style={{ width: '100%' }}
                onChange={onNumber((v) => updateSetting({ subPort: v }))} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subPath')} description={t('pages.settings.subPathDesc')}>
              <Input
                value={allSetting.subPath}
                placeholder="/sub/"
                onChange={(e) => updateSetting({ subPath: sanitizePath(e.target.value) })}
                onBlur={() => updateSetting({ subPath: normalizePath(allSetting.subPath) })}
              />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subURI')} description={t('pages.settings.subURIDesc')}>
              <Input value={allSetting.subURI} placeholder="(http|https)://domain[:port]/path/"
                onChange={(e) => updateSetting({ subURI: e.target.value })} />
            </SettingListItem>
          </>
        ),
      },
      {
        key: '2',
        label: catTabLabel(<InfoCircleOutlined />, t('pages.settings.information'), isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subEncrypt')} description={t('pages.settings.subEncryptDesc')}>
              <Switch checked={allSetting.subEncrypt} onChange={(v) => updateSetting({ subEncrypt: v })} />
            </SettingListItem>
            <SettingListItem
              paddings="small"
              title={t('pages.settings.remarkTemplate')}
              description={t('pages.settings.remarkTemplateDesc')}
            >
              <RemarkTemplateField
                value={allSetting.remarkTemplate}
                onChange={(v) => updateSetting({ remarkTemplate: v })}
                maxLength={256}
              />
            </SettingListItem>
            <SettingListItem
              paddings="small"
              title={t('pages.settings.subShowIdentityOnAllLinks')}
              description={t('pages.settings.subShowIdentityOnAllLinksDesc')}
            >
              <Switch
                checked={allSetting.subShowIdentityOnAllLinks}
                onChange={(v) => updateSetting({ subShowIdentityOnAllLinks: v })}
              />
            </SettingListItem>

            <SettingListItem paddings="small" title={t('pages.settings.subUpdates')} badge={<DefaultSettingTag settingKey="subUpdates" value={allSetting.subUpdates} />} description={t('pages.settings.subUpdatesDesc')}>
              <InputNumber value={allSetting.subUpdates} min={0} max={525600} style={{ width: '100%' }}
                onChange={onNumber((v) => updateSetting({ subUpdates: v }))} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subMaintenanceEnable')} description={t('pages.settings.subMaintenanceEnableDesc')}>
              <Switch checked={allSetting.subMaintenanceEnable} onChange={(v) => updateSetting({ subMaintenanceEnable: v })} />
            </SettingListItem>
            {allSetting.subMaintenanceEnable && (
              <>
                <SettingListItem paddings="small" title={t('pages.settings.subMaintenanceMode')} description={t('pages.settings.subMaintenanceModeDesc')}>
                  <Select
                    value={allSetting.subMaintenanceMode}
                    style={{ width: '100%' }}
                    options={[
                      { value: 'notice', label: t('pages.settings.subMaintenanceNotice') },
                      { value: 'fallback', label: t('pages.settings.subMaintenanceFallback') },
                    ]}
                    onChange={(v) => updateSetting({ subMaintenanceMode: v })}
                  />
                </SettingListItem>
                <SettingListItem paddings="small" title={t('pages.settings.subMaintenanceMessage')} description={t('pages.settings.subMaintenanceMessageDesc')}>
                  <Input.TextArea value={allSetting.subMaintenanceMessage} maxLength={256} showCount rows={3}
                    onChange={(e) => updateSetting({ subMaintenanceMessage: e.target.value })} />
                </SettingListItem>
                {allSetting.subMaintenanceMode === 'fallback' && (
                  <SettingListItem paddings="small" title={t('pages.settings.subMaintenanceFallbackLinks')} description={t('pages.settings.subMaintenanceFallbackLinksDesc')}>
                    <Input.TextArea value={allSetting.subMaintenanceFallbackLinks} rows={6} placeholder={'vless://...\ntrojan://...'}
                      onChange={(e) => updateSetting({ subMaintenanceFallbackLinks: e.target.value })} />
                  </SettingListItem>
                )}
              </>
            )}
          </>
        ),
      },
      {
        key: '3',
        label: catTabLabel(<IdcardOutlined />, t('pages.settings.profile'), isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subTitle')} description={t('pages.settings.subTitleDesc')}>
              <div><Input value={allSetting.subTitle} onChange={(e) => updateSetting({ subTitle: e.target.value })} /><small>{fa?'متغیرهای عنوان و پیام برنامه: ':'App title and announcement: '}<bdi dir="ltr">{'{USED} · {LEFT} · {TOTAL} · {DAYS}'}</bdi></small></div>
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subSupportUrl')} description={t('pages.settings.subSupportUrlDesc')}>
              <Input value={allSetting.subSupportUrl} placeholder="https://example.com"
                onChange={(e) => updateSetting({ subSupportUrl: e.target.value })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subProfileUrl')} description={t('pages.settings.subProfileUrlDesc')}>
              <Input value={allSetting.subProfileUrl} placeholder="https://example.com"
                onChange={(e) => updateSetting({ subProfileUrl: e.target.value })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subAnnounce')} description={t('pages.settings.subAnnounceDesc')}>
              <Input.TextArea value={allSetting.subAnnounce}
                onChange={(e) => updateSetting({ subAnnounce: e.target.value })} />
            </SettingListItem>
            <SettingListItem
              paddings="small"
              title={t('pages.settings.subThemeDir')}
              description={(
                <>
                  {t('pages.settings.subThemeDirDesc')}{' '}
                  <a
                    href="https://github.com/0fariid0/3x-ui/blob/main/docs/custom-subscription-templates.md"
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {t('pages.settings.subThemeDirDocs')}
                  </a>
                </>
              )}
            >
              <div style={{width:'100%',minWidth:0}}>
              <Select style={{width:'100%'}} value={!allSetting.subThemeDir?'builtin:neo-smart-usage':allSetting.subThemeDir.startsWith('builtin:')?allSetting.subThemeDir:'custom'}
                options={[...['neo-dashboard', 'neo-default', 'neo-eclipse', 'neo-glass', 'neo-minimal', 'neo-smart', 'neo-smart-usage', 'neo-smart-usage-ip', 'neo-subinfo', 'neo-vibrant'].map(name=>({label:name,value:'builtin:'+name})),{label:'قالب اصلی پنل',value:'builtin:classic'},{label:'مسیر سفارشی',value:'custom'}]}
                onChange={v=>updateSetting({subThemeDir:v==='custom'?'/etc/3x-ui/sub_templates/':v})}/>
              {!!allSetting.subThemeDir && !allSetting.subThemeDir.startsWith('builtin:') && <Input value={allSetting.subThemeDir} placeholder="/etc/3x-ui/sub_templates/my-theme/"
                onChange={(e) => updateSetting({ subThemeDir: e.target.value })} />}</div>
            </SettingListItem>
          </>
        ),
      },
      {
        key: '4',
        label: catTabLabel(<SafetyCertificateOutlined />, t('pages.settings.certs'), isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subCertPath')} description={t('pages.settings.subCertPathDesc')}>
              <Input value={allSetting.subCertFile} onChange={(e) => updateSetting({ subCertFile: e.target.value })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subKeyPath')} description={t('pages.settings.subKeyPathDesc')}>
              <Input value={allSetting.subKeyFile} onChange={(e) => updateSetting({ subKeyFile: e.target.value })} />
            </SettingListItem>
          </>
        ),
      },
      {
        key: '5',
        label: catTabLabel(<BranchesOutlined />, 'Happ', isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subEnableRouting')} description={t('pages.settings.subEnableRoutingDesc')}>
              <Switch checked={allSetting.subEnableRouting} onChange={(v) => updateSetting({ subEnableRouting: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subRoutingRules')} badge={remoteSourceBadge(allSetting.subRoutingRules)} description={t('pages.settings.subRoutingRulesDesc')}>
              <Input.TextArea value={allSetting.subRoutingRules} placeholder="happ://routing/onadd/... or https://.../DEFAULT.DEEPLINK"
                onChange={(e) => updateSetting({ subRoutingRules: e.target.value })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subHideSettings')} description={t('pages.settings.subHideSettingsDesc')}>
              <Switch checked={allSetting.subHideSettings} onChange={(v) => updateSetting({ subHideSettings: v })} />
            </SettingListItem>
          </>
        ),
      },
      {
        key: '6',
        label: catTabLabel(<NodeIndexOutlined />, 'Clash / Mihomo', isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subClashEnableRouting')} description={t('pages.settings.subClashEnableRoutingDesc')}>
              <Switch checked={allSetting.subClashEnableRouting} onChange={(v) => updateSetting({ subClashEnableRouting: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subClashRoutingRules')} badge={remoteSourceBadge(allSetting.subClashRules)} description={t('pages.settings.subClashRoutingRulesDesc')}>
              <Input.TextArea
                value={allSetting.subClashRules}
                rows={8}
                placeholder={'https://.../routing.yaml\n\nor inline rules:\nGEOSITE,category-ir,DIRECT'}
                onChange={(e) => updateSetting({ subClashRules: e.target.value })}
              />
            </SettingListItem>
          </>
        ),
      },
      {
        key: '7',
        label: catTabLabel(<CompassOutlined />, 'Incy', isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subIncyEnableRouting')} description={t('pages.settings.subIncyEnableRoutingDesc')}>
              <Switch checked={allSetting.subIncyEnableRouting} onChange={(v) => updateSetting({ subIncyEnableRouting: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subIncyRoutingRules')} badge={remoteSourceBadge(allSetting.subIncyRoutingRules)} description={t('pages.settings.subIncyRoutingRulesDesc')}>
              <Input.TextArea value={allSetting.subIncyRoutingRules} placeholder="incy://routing/onadd/... or https://.../DEFAULT.JSON"
                onChange={(e) => updateSetting({ subIncyRoutingRules: e.target.value })} />
            </SettingListItem>
          </>
        ),
      },
      {
        key: '8',
        label: catTabLabel(<CompassOutlined />, 'Streisand', isMobile),
        children: (
          <>
            <SettingListItem paddings="small" title={t('pages.settings.subStreisandEnableRouting')} description={t('pages.settings.subStreisandEnableRoutingDesc')}>
              <Switch checked={allSetting.subStreisandEnableRouting} onChange={(v) => updateSetting({ subStreisandEnableRouting: v })} />
            </SettingListItem>
            <SettingListItem paddings="small" title={t('pages.settings.subStreisandRoutingRules')} description={t('pages.settings.subStreisandRoutingRulesDesc')}>
              <Input.TextArea
                value={allSetting.subStreisandRoutingRules}
                rows={5}
                placeholder="streisand://import/route://..."
                onChange={(e) => updateSetting({ subStreisandRoutingRules: e.target.value.trim() })}
              />
            </SettingListItem>
          </>
        ),
      },
    ]} />
  );
}
