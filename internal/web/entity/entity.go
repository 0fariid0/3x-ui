package entity

import (
	"crypto/tls"
	"math"
	"net"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mhsanaei/3x-ui/v3/internal/util/common"
)

type Msg struct {
	Success bool   `json:"success"`
	Msg     string `json:"msg"`
	Obj     any    `json:"obj"`
}

type AllSetting struct {
	WebListen         string `json:"webListen" form:"webListen"`
	WebDomain         string `json:"webDomain" form:"webDomain"`
	WebPort           int    `json:"webPort" form:"webPort" validate:"gte=1,lte=65535"`
	WebCertFile       string `json:"webCertFile" form:"webCertFile"`
	WebKeyFile        string `json:"webKeyFile" form:"webKeyFile"`
	WebBasePath       string `json:"webBasePath" form:"webBasePath"`
	SessionMaxAge     int    `json:"sessionMaxAge" form:"sessionMaxAge" validate:"gte=1,lte=525600"`
	TrustedProxyCIDRs string `json:"trustedProxyCIDRs" form:"trustedProxyCIDRs"`
	PanelOutbound     string `json:"panelOutbound" form:"panelOutbound"`

	PageSize                  int    `json:"pageSize" form:"pageSize" validate:"gte=0,lte=1000"`
	ExpireDiff                int    `json:"expireDiff" form:"expireDiff" validate:"gte=0"`
	TrafficDiff               int    `json:"trafficDiff" form:"trafficDiff" validate:"gte=0,lte=100"`
	RemarkTemplate            string `json:"remarkTemplate" form:"remarkTemplate"`
	SubShowIdentityOnAllLinks bool   `json:"subShowIdentityOnAllLinks" form:"subShowIdentityOnAllLinks"`
	Datepicker                string `json:"datepicker" form:"datepicker"`

	TgBotEnable     bool   `json:"tgBotEnable" form:"tgBotEnable"`
	TgBotToken      string `json:"tgBotToken" form:"tgBotToken"`
	TgBotProxy      string `json:"tgBotProxy" form:"tgBotProxy"`
	TgBotAPIServer  string `json:"tgBotAPIServer" form:"tgBotAPIServer"`
	TgBotChatId     string `json:"tgBotChatId" form:"tgBotChatId"`
	TgRunTime       string `json:"tgRunTime" form:"tgRunTime"`
	TgBotBackup     bool   `json:"tgBotBackup" form:"tgBotBackup"`
	TgCpu           int    `json:"tgCpu" form:"tgCpu" validate:"gte=0,lte=100"`
	TgMemory        int    `json:"tgMemory" form:"tgMemory" validate:"gte=0,lte=100"`
	TgLang          string `json:"tgLang" form:"tgLang"`
	TgEnabledEvents string `json:"tgEnabledEvents" form:"tgEnabledEvents"`

	SmtpEnable         bool   `json:"smtpEnable" form:"smtpEnable"`
	SmtpHost           string `json:"smtpHost" form:"smtpHost"`
	SmtpPort           int    `json:"smtpPort" form:"smtpPort" validate:"gte=1,lte=65535"`
	SmtpUsername       string `json:"smtpUsername" form:"smtpUsername"`
	SmtpPassword       string `json:"smtpPassword" form:"smtpPassword"`
	SmtpFrom           string `json:"smtpFrom" form:"smtpFrom"`
	SmtpFromName       string `json:"smtpFromName" form:"smtpFromName"`
	SmtpTo             string `json:"smtpTo" form:"smtpTo"`
	SmtpEncryptionType string `json:"smtpEncryptionType" form:"smtpEncryptionType"`
	SmtpEnabledEvents  string `json:"smtpEnabledEvents" form:"smtpEnabledEvents"`
	SmtpCpu            int    `json:"smtpCpu" form:"smtpCpu" validate:"gte=0,lte=100"`
	SmtpMemory         int    `json:"smtpMemory" form:"smtpMemory" validate:"gte=0,lte=100"`

	OutboundDownThreshold int `json:"outboundDownThreshold" form:"outboundDownThreshold" validate:"gte=1,lte=100"`

	TimeLocation    string `json:"timeLocation" form:"timeLocation"`
	TwoFactorEnable bool   `json:"twoFactorEnable" form:"twoFactorEnable"`
	TwoFactorToken  string `json:"twoFactorToken" form:"twoFactorToken"`

	SubEnable                   bool   `json:"subEnable" form:"subEnable"`
	SubJsonEnable               bool   `json:"subJsonEnable" form:"subJsonEnable"`
	SubJsonAutoDetect           bool   `json:"subJsonAutoDetect" form:"subJsonAutoDetect"`
	SubJsonAlwaysArray          bool   `json:"subJsonAlwaysArray" form:"subJsonAlwaysArray"`
	SubJsonUserAgentRegex       string `json:"subJsonUserAgentRegex" form:"subJsonUserAgentRegex"`
	SubClashAutoDetect          bool   `json:"subClashAutoDetect" form:"subClashAutoDetect"`
	SubClashUserAgentRegex      string `json:"subClashUserAgentRegex" form:"subClashUserAgentRegex"`
	SubTitle                    string `json:"subTitle" form:"subTitle"`
	SubSupportUrl               string `json:"subSupportUrl" form:"subSupportUrl"`
	SubProfileUrl               string `json:"subProfileUrl" form:"subProfileUrl"`
	SubAnnounce                 string `json:"subAnnounce" form:"subAnnounce"`
	SubMaintenanceEnable        bool   `json:"subMaintenanceEnable" form:"subMaintenanceEnable"`
	SubMaintenanceMode          string `json:"subMaintenanceMode" form:"subMaintenanceMode"`
	SubMaintenanceMessage       string `json:"subMaintenanceMessage" form:"subMaintenanceMessage" validate:"omitempty,max=256"`
	SubMaintenanceFallbackLinks string `json:"subMaintenanceFallbackLinks" form:"subMaintenanceFallbackLinks"`
	SubEnableRouting            bool   `json:"subEnableRouting" form:"subEnableRouting"`
	SubRoutingRules             string `json:"subRoutingRules" form:"subRoutingRules"`
	SubIncyEnableRouting        bool   `json:"subIncyEnableRouting" form:"subIncyEnableRouting"`
	SubIncyRoutingRules         string `json:"subIncyRoutingRules" form:"subIncyRoutingRules"`
	SubStreisandEnableRouting   bool   `json:"subStreisandEnableRouting" form:"subStreisandEnableRouting"`
	SubStreisandRoutingRules    string `json:"subStreisandRoutingRules" form:"subStreisandRoutingRules"`
	SubListen                   string `json:"subListen" form:"subListen"`
	SubPort                     int    `json:"subPort" form:"subPort" validate:"gte=1,lte=65535"`
	SubPath                     string `json:"subPath" form:"subPath"`
	SubDomain                   string `json:"subDomain" form:"subDomain"`
	SubCertFile                 string `json:"subCertFile" form:"subCertFile"`
	SubKeyFile                  string `json:"subKeyFile" form:"subKeyFile"`
	SubUpdates                  int    `json:"subUpdates" form:"subUpdates" validate:"gte=0,lte=525600"`
	ExternalTrafficInformEnable bool   `json:"externalTrafficInformEnable" form:"externalTrafficInformEnable"`
	ExternalTrafficInformURI    string `json:"externalTrafficInformURI" form:"externalTrafficInformURI"`
	RestartXrayOnClientDisable  bool   `json:"restartXrayOnClientDisable" form:"restartXrayOnClientDisable"`
	AnomalyEnable               bool   `json:"anomalyEnable" form:"anomalyEnable"`
	AnomalySpikeMBPerMinute     int    `json:"anomalySpikeMBPerMinute" form:"anomalySpikeMBPerMinute" validate:"omitempty,gte=1,lte=1048576"`
	AnomalySustainedMBPerMinute int    `json:"anomalySustainedMBPerMinute" form:"anomalySustainedMBPerMinute" validate:"omitempty,gte=1,lte=1048576"`
	AnomalySustainedMinutes     int    `json:"anomalySustainedMinutes" form:"anomalySustainedMinutes" validate:"omitempty,gte=1,lte=1440"`
	AnomalySharedIPThreshold    int    `json:"anomalySharedIPThreshold" form:"anomalySharedIPThreshold" validate:"omitempty,gte=2,lte=10000"`
	AnomalyAction               string `json:"anomalyAction" form:"anomalyAction"`
	AnomalyActionMinutes        int    `json:"anomalyActionMinutes" form:"anomalyActionMinutes" validate:"omitempty,gte=1,lte=10080"`
	AnomalyThrottleInboundId    int    `json:"anomalyThrottleInboundId" form:"anomalyThrottleInboundId" validate:"gte=0"`
	AnomalyCooldownMinutes      int    `json:"anomalyCooldownMinutes" form:"anomalyCooldownMinutes" validate:"omitempty,gte=1,lte=10080"`
	AnomalyHistoryDays          int    `json:"anomalyHistoryDays" form:"anomalyHistoryDays" validate:"omitempty,gte=1,lte=3650"`
	ScheduledRestartEnable      bool   `json:"scheduledRestartEnable" form:"scheduledRestartEnable"`
	ScheduledRestartInterval    int    `json:"scheduledRestartInterval" form:"scheduledRestartInterval"`
	ScheduledRestartUnit        string `json:"scheduledRestartUnit" form:"scheduledRestartUnit"`
	ScheduledRestartPanel       bool   `json:"scheduledRestartPanel" form:"scheduledRestartPanel"`
	XrayHealthEnable            bool   `json:"xrayHealthEnable" form:"xrayHealthEnable"`
	XrayHealthFailureThreshold  int    `json:"xrayHealthFailureThreshold" form:"xrayHealthFailureThreshold" validate:"omitempty,gte=1,lte=60"`
	XrayHealthRestartCooldown   int    `json:"xrayHealthRestartCooldown" form:"xrayHealthRestartCooldown" validate:"omitempty,gte=1,lte=1440"`
	XrayHealthMaxRestarts       int    `json:"xrayHealthMaxRestarts" form:"xrayHealthMaxRestarts" validate:"omitempty,gte=1,lte=100"`
	XrayHealthWindowMinutes     int    `json:"xrayHealthWindowMinutes" form:"xrayHealthWindowMinutes" validate:"omitempty,gte=1,lte=1440"`
	SubEncrypt                  bool   `json:"subEncrypt" form:"subEncrypt"`
	SubURI                      string `json:"subURI" form:"subURI"`
	SubJsonPath                 string `json:"subJsonPath" form:"subJsonPath"`
	SubJsonURI                  string `json:"subJsonURI" form:"subJsonURI"`
	SubClashEnable              bool   `json:"subClashEnable" form:"subClashEnable"`
	SubClashPath                string `json:"subClashPath" form:"subClashPath"`
	SubClashURI                 string `json:"subClashURI" form:"subClashURI"`
	SubClashEnableRouting       bool   `json:"subClashEnableRouting" form:"subClashEnableRouting"`
	SubClashRules               string `json:"subClashRules" form:"subClashRules"`
	SubJsonMux                  string `json:"subJsonMux" form:"subJsonMux"`
	SubJsonRules                string `json:"subJsonRules" form:"subJsonRules"`
	SubJsonFinalMask            string `json:"subJsonFinalMask" form:"subJsonFinalMask"`
	SubThemeDir                 string `json:"subThemeDir" form:"subThemeDir"`
	SubHideSettings             bool   `json:"subHideSettings" form:"subHideSettings"`
	SubJsonPolicy               string `json:"subJsonPolicy" form:"subJsonPolicy"`
	SubJsonDnsBlock             string `json:"subJsonDnsBlock" form:"subJsonDnsBlock"`
	SubClashAliases             bool   `json:"subClashAliases" form:"subClashAliases"`
	SubExternalUserAgent        string `json:"subExternalUserAgent" form:"subExternalUserAgent"`
	SubRateLimit                int    `json:"subRateLimit" form:"subRateLimit"`
	SubRateLimitEnable          bool   `json:"subRateLimitEnable" form:"subRateLimitEnable"`
	NetworkTrafficInterface     string `json:"networkTrafficInterface" form:"networkTrafficInterface"`
	NetworkTrafficMode          string `json:"networkTrafficMode" form:"networkTrafficMode"`
	SubCalendarExpireInclusive  bool   `json:"subCalendarExpireInclusive" form:"subCalendarExpireInclusive"`
	SubHwidRejectWithConfig     bool   `json:"subHwidRejectWithConfig" form:"subHwidRejectWithConfig"`

	LdapEnable             bool   `json:"ldapEnable" form:"ldapEnable"`
	LdapHost               string `json:"ldapHost" form:"ldapHost"`
	LdapPort               int    `json:"ldapPort" form:"ldapPort" validate:"gte=0,lte=65535"`
	LdapUseTLS             bool   `json:"ldapUseTLS" form:"ldapUseTLS"`
	LdapInsecureSkipVerify bool   `json:"ldapInsecureSkipVerify" form:"ldapInsecureSkipVerify"`
	LdapBindDN             string `json:"ldapBindDN" form:"ldapBindDN"`
	LdapPassword           string `json:"ldapPassword" form:"ldapPassword"`
	LdapBaseDN             string `json:"ldapBaseDN" form:"ldapBaseDN"`
	LdapUserFilter         string `json:"ldapUserFilter" form:"ldapUserFilter"`
	LdapUserAttr           string `json:"ldapUserAttr" form:"ldapUserAttr"`
	LdapVlessField         string `json:"ldapVlessField" form:"ldapVlessField"`
	LdapSyncCron           string `json:"ldapSyncCron" form:"ldapSyncCron"`
	LdapFlagField          string `json:"ldapFlagField" form:"ldapFlagField"`
	LdapTruthyValues       string `json:"ldapTruthyValues" form:"ldapTruthyValues"`
	LdapInvertFlag         bool   `json:"ldapInvertFlag" form:"ldapInvertFlag"`
	LdapInboundTags        string `json:"ldapInboundTags" form:"ldapInboundTags"`
	LdapAutoCreate         bool   `json:"ldapAutoCreate" form:"ldapAutoCreate"`
	LdapAutoDelete         bool   `json:"ldapAutoDelete" form:"ldapAutoDelete"`
	LdapDefaultTotalGB     int    `json:"ldapDefaultTotalGB" form:"ldapDefaultTotalGB" validate:"gte=0"`
	LdapDefaultExpiryDays  int    `json:"ldapDefaultExpiryDays" form:"ldapDefaultExpiryDays" validate:"gte=0"`
	LdapDefaultLimitIP     int    `json:"ldapDefaultLimitIP" form:"ldapDefaultLimitIP" validate:"gte=0"`

	WarpUpdateInterval int `json:"warpUpdateInterval" form:"warpUpdateInterval" validate:"gte=0"`
}

type AllSettingView struct {
	AllSetting

	HasTgBotToken     bool `json:"hasTgBotToken"`
	HasTwoFactorToken bool `json:"hasTwoFactorToken"`
	HasLdapPassword   bool `json:"hasLdapPassword"`
	HasApiToken       bool `json:"hasApiToken"`
	HasWarpSecret     bool `json:"hasWarpSecret"`
	HasNordSecret     bool `json:"hasNordSecret"`
	HasSmtpPassword   bool `json:"hasSmtpPassword"`
}

func pathHasForbiddenChar(s string) bool {
	for _, r := range s {
		if r == '\\' || r == ' ' || r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func (s *AllSetting) CheckValid() error {
	if s.WebListen != "" {
		ip := net.ParseIP(s.WebListen)
		if ip == nil {
			return common.NewError("web listen is not valid ip:", s.WebListen)
		}
	}

	if s.SubListen != "" {
		ip := net.ParseIP(s.SubListen)
		if ip == nil {
			return common.NewError("Sub listen is not valid ip:", s.SubListen)
		}
	}

	if s.WebPort <= 0 || s.WebPort > math.MaxUint16 {
		return common.NewError("web port is not a valid port:", s.WebPort)
	}

	if s.SubPort <= 0 || s.SubPort > math.MaxUint16 {
		return common.NewError("Sub port is not a valid port:", s.SubPort)
	}

	if s.ScheduledRestartInterval == 0 {
		s.ScheduledRestartInterval = 24
	}
	if s.ScheduledRestartUnit == "" {
		s.ScheduledRestartUnit = ScheduledRestartUnitHours
	}
	if _, err := ScheduledRestartDuration(s.ScheduledRestartInterval, s.ScheduledRestartUnit); err != nil {
		return common.NewError("scheduled restart setting is invalid:", err)
	}
	if s.XrayHealthFailureThreshold == 0 {
		s.XrayHealthFailureThreshold = 2
	}
	if s.XrayHealthRestartCooldown == 0 {
		s.XrayHealthRestartCooldown = 5
	}
	if s.XrayHealthMaxRestarts == 0 {
		s.XrayHealthMaxRestarts = 3
	}
	if s.XrayHealthWindowMinutes == 0 {
		s.XrayHealthWindowMinutes = 30
	}

	if s.SubMaintenanceMode == "" {
		s.SubMaintenanceMode = "notice"
	}
	if s.SubMaintenanceMode != "notice" && s.SubMaintenanceMode != "fallback" {
		return common.NewError("subscription maintenance mode must be notice or fallback")
	}
	if utf8.RuneCountInString(s.SubMaintenanceMessage) > 256 {
		return common.NewError("subscription maintenance message is too long")
	}
	if len(s.SubMaintenanceFallbackLinks) > 128*1024 {
		return common.NewError("subscription maintenance fallback list is too large")
	}
	if s.AnomalySpikeMBPerMinute == 0 {
		s.AnomalySpikeMBPerMinute = 1024
	}
	if s.AnomalySustainedMBPerMinute == 0 {
		s.AnomalySustainedMBPerMinute = 512
	}
	if s.AnomalySustainedMinutes == 0 {
		s.AnomalySustainedMinutes = 10
	}
	if s.AnomalySharedIPThreshold == 0 {
		s.AnomalySharedIPThreshold = 5
	}
	if s.AnomalyActionMinutes == 0 {
		s.AnomalyActionMinutes = 30
	}
	if s.AnomalyCooldownMinutes == 0 {
		s.AnomalyCooldownMinutes = 60
	}
	if s.AnomalyHistoryDays == 0 {
		s.AnomalyHistoryDays = 30
	}
	if s.AnomalySpikeMBPerMinute < 1 || s.AnomalySpikeMBPerMinute > 1048576 ||
		s.AnomalySustainedMBPerMinute < 1 || s.AnomalySustainedMBPerMinute > 1048576 ||
		s.AnomalySustainedMinutes < 1 || s.AnomalySustainedMinutes > 1440 ||
		s.AnomalySharedIPThreshold < 2 || s.AnomalySharedIPThreshold > 10000 ||
		s.AnomalyActionMinutes < 1 || s.AnomalyActionMinutes > 10080 ||
		s.AnomalyCooldownMinutes < 1 || s.AnomalyCooldownMinutes > 10080 ||
		s.AnomalyHistoryDays < 1 || s.AnomalyHistoryDays > 3650 || s.AnomalyThrottleInboundId < 0 {
		return common.NewError("abnormal usage settings are outside the allowed range")
	}
	if s.AnomalyAction == "" {
		s.AnomalyAction = "alert"
	}
	if s.AnomalyAction != "alert" && s.AnomalyAction != "disable" && s.AnomalyAction != "throttle" {
		return common.NewError("anomaly action must be alert, disable, or throttle")
	}
	if s.AnomalyAction == "throttle" && s.AnomalyEnable && s.AnomalyThrottleInboundId <= 0 {
		return common.NewError("anomaly throttle inbound is required when throttle action is selected")
	}

	if (s.SubPort == s.WebPort) && listenAddressesConflict(s.WebListen, s.SubListen) {
		return common.NewError("Sub and Web could not use same ip:port, ", s.SubListen, ":", s.SubPort, " & ", s.WebListen, ":", s.WebPort)
	}

	if s.WebCertFile != "" || s.WebKeyFile != "" {
		_, err := tls.LoadX509KeyPair(s.WebCertFile, s.WebKeyFile)
		if err != nil {
			return common.NewErrorf("cert file <%v> or key file <%v> invalid: %v", s.WebCertFile, s.WebKeyFile, err)
		}
	}

	if s.SubCertFile != "" || s.SubKeyFile != "" {
		_, err := tls.LoadX509KeyPair(s.SubCertFile, s.SubKeyFile)
		if err != nil {
			return common.NewErrorf("cert file <%v> or key file <%v> invalid: %v", s.SubCertFile, s.SubKeyFile, err)
		}
	}

	for _, p := range []struct {
		name  string
		value string
	}{
		{"web base path", s.WebBasePath},
		{"subscription path", s.SubPath},
		{"subscription JSON path", s.SubJsonPath},
		{"subscription Clash path", s.SubClashPath},
	} {
		if pathHasForbiddenChar(p.value) {
			return common.NewError("URI path contains an invalid character:", p.name)
		}
	}

	if !strings.HasPrefix(s.WebBasePath, "/") {
		s.WebBasePath = "/" + s.WebBasePath
	}
	if !strings.HasSuffix(s.WebBasePath, "/") {
		s.WebBasePath += "/"
	}
	if !strings.HasPrefix(s.SubPath, "/") {
		s.SubPath = "/" + s.SubPath
	}
	if !strings.HasSuffix(s.SubPath, "/") {
		s.SubPath += "/"
	}

	if !strings.HasPrefix(s.SubJsonPath, "/") {
		s.SubJsonPath = "/" + s.SubJsonPath
	}
	if !strings.HasSuffix(s.SubJsonPath, "/") {
		s.SubJsonPath += "/"
	}

	if !strings.HasPrefix(s.SubClashPath, "/") {
		s.SubClashPath = "/" + s.SubClashPath
	}
	if !strings.HasSuffix(s.SubClashPath, "/") {
		s.SubClashPath += "/"
	}

	for cidr := range strings.SplitSeq(s.TrustedProxyCIDRs, ",") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		if ip := net.ParseIP(cidr); ip != nil {
			continue
		}
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return common.NewError("trusted proxy CIDR is not valid:", cidr)
		}
	}

	_, err := time.LoadLocation(s.TimeLocation)
	if err != nil {
		return common.NewError("time location not exist:", s.TimeLocation)
	}

	if s.SmtpFrom != "" {
		if _, err := mail.ParseAddress(s.SmtpFrom); err != nil {
			return common.NewError("SMTP from address is not valid:", s.SmtpFrom)
		}
	}

	return nil
}

// listenAddressesConflict reports whether two listen addresses on the same port
// would collide at bind time. A wildcard listen ("", "0.0.0.0", "::") overlaps
// every address, so it conflicts with anything on that port; two specific
// addresses conflict only when identical.
func listenAddressesConflict(a, b string) bool {
	if a == b {
		return true
	}
	return isWildcardListen(a) || isWildcardListen(b)
}

func isWildcardListen(listen string) bool {
	if listen == "" {
		return true
	}
	if ip := net.ParseIP(listen); ip != nil {
		return ip.IsUnspecified()
	}
	return false
}

type SubscriptionDisplayHost struct {
	Enable     bool                   `json:"enable" form:"enable"`
	Remark     string                 `json:"remark" form:"remark" validate:"omitempty,max=256"`
	Priorities *[]DisplayHostPriority `json:"priorities,omitempty" form:"priorities" validate:"omitempty,dive"`
}

type DisplayHostPriority struct {
	InboundId   int    `json:"inboundId" validate:"required,gt=0" example:"1"`
	HostGroupId string `json:"hostGroupId" validate:"omitempty,max=128"`
	Address     string `json:"address" validate:"omitempty,max=512"`
}

type HostGroup struct {
	GroupId    string   `json:"groupId"`
	InboundIds []int    `json:"inboundIds" validate:"required,min=1"`
	Hosts      []string `json:"hosts" validate:"omitempty"`

	SortOrder              int               `json:"sortOrder"`
	Remark                 string            `json:"remark" validate:"omitempty,max=256"`
	ServerDescription      string            `json:"serverDescription" validate:"omitempty,max=64"`
	IsDisabled             bool              `json:"isDisabled"`
	IsHidden               bool              `json:"isHidden"`
	Tags                   []string          `json:"tags"`
	Port                   int               `json:"port" validate:"gte=0,lte=65535"`
	Security               string            `json:"security" validate:"omitempty,oneof=same tls none reality"`
	Sni                    string            `json:"sni"`
	HostHeader             string            `json:"hostHeader"`
	HostHeaders            map[string]string `json:"hostHeaders"`
	Path                   string            `json:"path"`
	Alpn                   []string          `json:"alpn"`
	Fingerprint            string            `json:"fingerprint"`
	CidrCount              int               `json:"cidrCount" form:"cidrCount"`
	OverrideSniFromAddress bool              `json:"overrideSniFromAddress"`
	KeepSniBlank           bool              `json:"keepSniBlank"`
	PinnedPeerCertSha256   []string          `json:"pinnedPeerCertSha256"`
	VerifyPeerCertByName   string            `json:"verifyPeerCertByName"`
	AllowInsecure          bool              `json:"allowInsecure"`
	EchConfigList          string            `json:"echConfigList"`
	MuxParams              string            `json:"muxParams"`
	SockoptParams          string            `json:"sockoptParams"`
	FinalMask              string            `json:"finalMask"`
	VlessRoute             string            `json:"vlessRoute"`
	ExcludeFromSubTypes    []string          `json:"excludeFromSubTypes"`
	NodeGuids              []string          `json:"nodeGuids"`
	MihomoIpVersion        string            `json:"mihomoIpVersion" validate:"omitempty,oneof=dual ipv4 ipv6 ipv4-prefer ipv6-prefer"`
	MihomoX25519           bool              `json:"mihomoX25519"`
	ShuffleHost            bool              `json:"shuffleHost"`
	EnabledClientEmails    []string          `json:"enabledClientEmails,omitempty"`
}
