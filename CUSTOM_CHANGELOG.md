## v3.9.44 — Xray 26.12.22

- Persist ten recent unexpected core exits, import available legacy reports and show Tehran timestamps, bounded diagnostics and remediation. Check bot renewal with both traffic modes. Convert legacy xDNS runtime settings for 26.12.22.
- Use cb0b20ee851d for the bundled Linux core and panel API. Adapt local traffic accounting, IP control and probe fallback to the new dispatcher. Keep the UDP capacity guard and bounded panic reports from v3.9.43.
- Normalize single legacy vnext/servers outbounds at runtime and for live API changes without rewriting stored configs. Reject ambiguous multi-server entries instead of dropping destinations.

## v3.9.43 — Xray UDP capacity and crash reports

- Reject short writes or insufficient encoding space in the bundled Shadowsocks UDP codec; leave other protocols and buffer contracts unchanged.
- Capture split runtime panic traces on exit (up to 256 KiB) and use fractional timestamps. Install the bundled Fara core to receive the UDP fix.

## v3.9.42 — traffic gift migration fix

- Include traffic gift records in database migration and SQLite export. Includes v3.9.41 gifts for direct upgrades from v3.9.40.

## v3.9.41 — traffic gifts

- Review recipients across pages, exclude unlimited quotas and undo a gift within six hours. Manual adjustments remain separate.

## v3.9.40 — bot trash integration

- Authenticated POST clients/trash/usage reads archived counters without enabling a service. POST clients/trash/renew restores and applies the final quota, expiry, usage mode and selected inbounds atomically. Requires the matching identity and unexpired single-use trash ID.

## v3.9.39 — compact local traffic

- Responsive private IP cards with independent theme styling and a remembered MB/s or Mbps display preference.
- Build and verify seven Linux archives for both release channels.

## v3.9.38 — local IP traffic

- Settings: name private source IPs and monitor distinct connected accounts, upload/download rates, peak, volume and average over one or five minutes.
- Fara core keeps up to 60 five-second samples for 512 private addresses in memory. Idle meters expire after five minutes. Names persist independently.

## v3.9.37 — site probe recovery

- Retry temporary listener setup once using the current core and API port. Surface setup failures in the dashboard and warning log.
- Use the live HandlerService without requiring a private RPC when the default is freedom. Keep the Fara safeguard for other defaults.

## v3.9.36 — HWID visibility and slot accounting

- Keep the 32 most recent passive device fingerprints for successful unlimited subscription updates with X-HWID. Passive devices do not occupy limited slots.
- Enforce limits for raw JSON and Clash downloads. Preserve device details across partial updates and preserve the configured limit when API updates omit it.
- Show refreshable device lists, effective shared limits, errors and separate usage counts in the client info and edit dialogs.

## v3.9.35 — bundled subscription themes, recovery and diagnostics

- Bundle ten themes from https://github.com/0fariid0/NeoTemplate. Default to neo-smart-usage with connection status and Persian last visit in Tehran time. Keep custom paths and classic SPA available.
- Retain client snapshots for seven days after single/bulk removal; restore credentials, traffic and inbound links with conflict checks.
- Add on-demand account and local core comparison, routing overlap hints, last unexpected exit and Linux OOM detection.
- Distinguish probe failures and show available HTTP egress metadata. Validate current config and test downloaded Xray before stopping the active core.

## v3.9.34 — panel session migration

- Include PanelSession in cross-database migration, matching the runtime schema.

## v3.9.33 — client status audit and session management

- Record status transitions separately from generic settings, including automatic depletion, anomaly actions and request attribution.
- Add an unlisted owner-only page with per-session revocation, grouped bot logins, and server-side expiry. Existing browsers must log in again.
- Support optional X-Panel-Bot login labels and named API token attribution without storing raw credentials in events.

## v3.9.32 — outbound checks on the dashboard

- Test selected Xray outbounds alongside sites with a saved mode for each outbound.
- Distinguish outbound chips in blue and wrap dashboard results onto two visible rows on phones.

## v3.9.31 — dashboard site check shortcuts

- Start all saved site checks directly from the dashboard, or open settings via a separate button.

## v3.9.30 — single result per site check

- Check through the matching live Xray route. If no rule matches, only the probe uses a direct connection, independently of the live default outbound.
- Show one result per site and give the overview tiles subtle accents.

## v3.9.29 — dashboard site connectivity checks

- Compare HTTP response time directly from the server and through live Xray routing every 10 minutes or on demand.
- Add editable preset targets with favorites and ordering in a compact overview card.

## v3.9.28 — per-outbound routing shortcuts and lightweight client stats

- Show one Warp-style Basic Routing row for each outbound opted in through its form. Turning off the shortcut leaves any saved routing rules in place.
- Restore per-client traffic and online status in lightweight relay mode. Keep access logs, IP limits, quota enforcement and background analytics paused.

## v3.9.27 — custom outbound quick controls

- Replace the dedicated Proton controls with a generic outbound editor and per-outbound domain and IP routing with Geosite and GeoIP search.
- Preserve existing saved outbounds and routing rules, including previously configured WireGuard connections.

## v3.9.26 — forwarding-only relay mode

- Add `x-ui swap` to inspect, create, enable and remove a dedicated Linux swap file that persists across reboots.

- Pause IP enforcement, traffic accounting, quota and expiry checks, access logging and optional background jobs in light relay mode. Preserve settings, routing, user management and the Xray watchdog.
- Display only host CPU and RAM in the light dashboard. A running core restarts when switching modes.

## v3.9.25 — Xray restart diagnostics and light CPU display

- Report early startup failures and show the core error directly on Overview. Refresh Xray state independently of host metric sampling.
- Show a single host CPU value in light relay mode.

## v3.9.24 — fix light relay mode confirmation

- Accept both JSON and URL-encoded confirmation bodies for the light relay mode, including requests from cached v3.9.23 panel pages.

## v3.9.23 — light relay mode

- Add reversible, opt-in light mode for relay servers. Pause detailed history, automatic notifications and anomaly detection, while retaining client management and quota, expiry and IP enforcement.

## v3.9.22 — fix Xray crash when XUDP closes

- Preserve XUDP session detach and reuse with the per-account IP gate reader.

## v3.9.21 — geodata browser for basic routing

- Add database search to blocked and direct IPs and domains, IPv4, WARP and NordVPN, using the same control as Proton VPN.

## v3.9.20 — compact dashboard and client counters

- Show global client totals, online, active, expiring, depleted and disabled counts on the overview, with a link to Clients.
- Keep existing charts, traffic ranges, usage alerts and server details in a tighter mobile and desktop layout.

## v3.9.19 — stable Proton outbound

- Import Proton into the fixed proton-free outbound, updating it in place. Basic Routing detects the outbound automatically.
- Recognize older Proton tags and migrate existing route references on import; require an explicit choice if multiple legacy outbounds exist.

## v3.9.18 — compact Proton routing

- Match the existing service dropdowns in Basic Routing; keep Geosite database search next to Proton and preserve existing IP rules.

## v3.9.17 — Proton basic routing and database search

- Add editable Proton domain and IP rules to Basic Routing. Search categories and entries in installed Geosite and GeoIP files.
- Keep configuration inputs and routing controls within mobile viewport; explain masked keys.

## v3.9.16 — Proton VPN Free outbound

- Add Proton VPN WireGuard .conf import from Outbounds and Routing. Select the resulting tag in routing rules. Preserve existing rules, the default outbound and the NordVPN integration.

## v3.9.15 — restore legacy quota and expiry snapshots

- Hide only generic updated notices without structured service details. Restore legacy quota/expiry snapshots, including zero/unlimited values, and retain inbound events in change history.
- Retrieve legacy snapshots with an independent budget; preserve stored records.

## v3.9.14 — hide generic settings-change notices

- Hide all generic updated events, including historical records, from both report tabs. Exclude them from service-history retrieval budgets. Preserve specific quota, expiry, inbound and IP events and stored audit data.

## v3.9.13 — keep the IP tab exclusive to IP events

- Move all non-IP changes, including legacy user-settings events, back to change history. Only ip_ events enter the IP tab.
- Apply the same split to independent backend history budgets. Preserve all stored records and prior features.

## v3.9.12 — separate service history and show both IP block engines

- Keep quota/expiry and inbound attachment changes in service history; move IP and other activity into a separate tab without deleting stored events.
- Fetch independent 200-event budgets for service and other activity so IP chatter cannot crowd renewals out of the report.
- Show host and account blocks together, label their actual scope and route unban to the correct engine; show a confirmed host ban in account observations too. Keep failed engine reads visible.
- Preserve every v3.9.11 source file and existing settings. Core enforcement logic unchanged; bundled core build labels advanced to 3.9.12.

## v3.9.11 — account/source isolation, IP-limit evidence and reporting

- Add the pinned Fara Xray core build: a reviewed dispatcher/transport hook closes only authenticated account/source streams, including the raw splice path. Preserve the outer traffic stats writer so user quota accounting remains intact. No extra listener/port. The original core APIs and protocols remain present.
- Account+IP enforcement is selectable in IP settings; manual IP-manager actions default to this safer scope. Legacy API requests with no scope and host enforcement keep their original host-wide behavior. Missing core support is an error; never fall back to a host firewall ban.
- Persist scoped blocks and restore after core restart without extending expiry; keep independent blocks for accounts sharing the same IP. Use core live state for listing. Refuse stock-core replacement while scoped enforcement or active scoped blocks require Fara capabilities.
- Add configurable network-switch grace and consecutive-scan confirmation. Defaults preserve previous timing. Reset evidence after an intervening scan without that account/excess. Add persisted account-specific or host-wide reconnect grace after manual unban.
- Recheck host-wide shared-IP observations immediately before queuing a Fail2ban log action. This remains best-effort; use account scope for isolation.
- Add IP observation states and scan freshness. A failed scan does not claim that clients disconnected. History uses actual observation time, not an old dispatch/start timestamp.
- Record changed IP-limit decisions with retained/excess/protected addresses and reason. Add per-server diagnostics, exact account/IP/reason search, selectable time range, recent history and active-ban countdowns. Dates use the panel calendar.
- Add named, expiring IP/CIDR exceptions while preserving existing exemptions and mandatory tunnel exclusions. Add optional rate-limited Telegram decision notifications through the existing internal bot; off by default.
- Add settings timing preview and parameter help. Existing host bans are not automatically cleared by changing mode, disabling enforcement or adding an exemption.
- Deliberately excluded: per-user/inbound policy overrides (8), report-only enforcement mode (9), progressive bans (11), new cluster-wide limit policy (12), and IPv6 device/prefix grouping (13). Core source-literal decoding is only for interoperability with its existing bracketed address representation.
- All v3.9.10 tracked files retained. All enforcing nodes need this version and the bundled core for scoped disconnects. Protocol paths without an authenticated account/source identity cannot be isolated by this mechanism; this is not device identification behind NAT. MTProto sidecar is not an Xray dispatcher stream.

## v3.9.10 — shared-IP protection and refreshed IP reports

- Automatic limit enforcement prioritizes addresses recently observed for other accounts on this host. Select unshared excess addresses instead; if all excess addresses are shared, skip their global firewall ban. This is best-effort observation-based protection, not per-account firewall isolation.
- Existing bans and manual host-wide bans remain unchanged. Unobserved users cannot be guaranteed protected; separate account/source enforcement requires core-level support.
- IP report modal refreshes every 10 seconds while visible, without overlapping its own requests. Display expires entries outside the configured recent-IP grace window, preferring actual observation timestamps so long-running connections remain visible.
- Core-reported lingering connections are not forcibly declared disconnected merely because their dispatch timestamp is old. Live API results remain authoritative; this does not infer individual devices behind one NAT.
- Short per-setting help explains increasing/decreasing values in Persian and English (fallback in other locales).
- All v3.9.9 source files and custom features retained. No live firewall changes or automatic clearing of old bans.

## v3.9.9 — keep accepted IPs and manage blocking from panel settings

- Preserve accepted live IP slots across scans and job restarts, even when their last activity becomes newer. Reject new excess IPs; deterministic ordering on first observation. Enforce the first scan instead of silently accepting all IPs.
- New Settings → IP blocking section: select this server or an enabled node, automatic enforcement toggle, ban duration/permanent bans, retry count/window, check interval, recent-IP grace/retention, explicit IP/CIDR exclusions, and optional whole-user disconnect.
- Whole-user disconnect defaults off so accepted sessions are not deliberately interrupted. GRE-TUN local exclusions remain mandatory and visible as before.
- Persist timing in a dedicated Fail2ban override and panel policy in the database; verify runtime setters and roll back partial failures. No service restart or active-ban flush on save. Existing bans retain their previous expiry.
- Open the existing blocked-IP manager directly for the selected server. Preserve shared-IP lookup and existing manual block/unblock checks.
- All enforcing nodes require this version. Settings target one server, not a cluster-wide broadcast. Automatic blocking off does not remove old bans. Exemptions do not automatically unban existing entries.
- Preserve legacy Fail2ban log wording for compatibility with installed filters. IP bans still affect other users sharing that public IP on the same host.
- Fix a time-dependent test fixture that selected yesterday at the current hour; report behavior is unchanged.

## v3.9.8 — Preserve tunnel observations without counting them toward IP limits

- Exclude GRE-TUN internal ranges 10.10.0.0/16, 10.20.0.0/16, 10.30.0.0/16 and 10.40.0.0/16 from IP-limit counting and automatic ban selection, including IPv4-mapped IPv6 forms. Preserve observations and per-node attribution.
- Reject new manual bans of those tunnel addresses at the API. Existing bans are not silently changed; the unban API remains available for recovery.
- Move observed local tunnel addresses into a compact strip above client IPs, with server/time on hover and no action buttons. Count only non-tunnel observations in the client tab; compact tables and controls.
- Keep public/other private IP enforcement, original subscription behavior and release targets unchanged. Requires all enforcing nodes to update. This does not recover real client IPs when a tunnel only supplies its local source address.

## v3.9.7 — Fix IP block requests and show shared-IP users

- Send explicit JSON for block/unblock; accept JSON and form bodies for cached older frontends. Display errors inside confirmation.
- Show recent users sharing an IP with last-seen times on the exact selected server, in both IP tabs, manual lookup and confirmation.
- Canonicalize IPv6/mapped IPv4 and deduplicate names within existing 30-minute observation retention. Do not mix other servers or imply simultaneous online sessions.
- Preserve all previous files, settings, subscription behavior and platform release targets. No database migration or firewall configuration change.

## v3.9.6 — IP block management

- Add manual IPv4/IPv6 block and unblock controls to the existing client IP log, with confirmation of the selected server and an independent active-blocks tab.
- Read actual Fail2ban 3x-ipl membership, including automatic bans; display manual/automatic origin and timestamps when metadata is available. Missing metadata remains unknown.
- Address nodes by numeric ID, authenticate remote requests, and keep node caches separate. Remote nodes require this release too.
- Validate addresses, invoke Fail2ban without a shell, serialize manual changes, verify their result, and persist manual actions independently of usage retention.
- Preserve existing log-clear behavior, selected Jalali calendar, renewal history, subscription priorities, naming and build targets. No source files or settings removed.
- Requires the existing Linux Fail2ban 3x-ipl jail and permissions. Ban duration follows its configuration; this does not manage unrelated firewall or SSH bans.

## v3.9.5 — Focused renewal history

- Hide subscription-link visibility and external-link change events in the panel history, including existing entries. Keep their stored records and the actual link settings unchanged.
- Show remaining days before and after each expiry change, measured at the recorded event time. Show zero-day changes explicitly and retain expiry dates, unlimited status and delayed first-use validity.
- Disable the Git pager in the release publishing script so publication continues without waiting for q.

## v3.9.4 — Report calendar and persistent client change history

- Apply the selected Jalali/Gregorian calendar to report dates, outbound subscription refresh dates, geodata timestamps, IP timestamps, API token dates and built-in Telegram/email reports. Refresh the calendar preference after settings saves and window focus. Preserve legacy IP time strings in the API and add a numeric timestamp for panel rendering.
- Record successful quota and expiry changes at the shared client persistence layer, including manual edits, current client APIs, legacy inbound client APIs and bulk adjustments. Store exact before/after byte limits and expiry timestamps, signed changes and event time. Repeated identical writes across inbounds produce no extra event.
- Record before/after usage counters for client resets and manual adjustments. Preserve renewal, quota/expiry and reset history independently of usage retention and show the latest 200 events independently of the chart range.
- Render structured history in the selected calendar; normalize legacy translation placeholders without altering uppercase subscription remark variables; isolate mixed Persian/numeric report values.
- No database schema change. Existing custom subscription naming, display priorities, HWID and configuration generation remain in the source. Detailed changes cannot be reconstructed for edits made before this update.

## v3.9.3

- Fix recent subscription app ordering for requests arriving within the same millisecond or after clock changes.
- Publish stable releases only after all seven Linux targets and Windows amd64 packages and checksums have passed verification.
- Preserve original RAW, JSON and Clash names while rendering the prioritized display config independently.
- Skip priorities that cannot generate a config in the requested format; retain the existing final fallback.
- Fix priority count interpolation, mobile layout, empty Host addresses and null API priorities.
- Preserve all tracked source files, Windows OpenSSL installer and VS Code files.

## v3.9.2

- Added ordered real-config priorities for the permanent subscription display entry.
- Preserved the existing display name and all original subscription configurations.
- Added automatic fallback to the previous informational config when no priority is available.

## v3.9.1

- Show the first 12 hash characters as a device fingerprint in the admin HWID list; raw HWIDs and full hashes remain private.
- Apply Shadowsocks multi-user changes through per-user operations, including the correct cipher for 2022 accounts.
- Preserve the Shadowsocks listener during client-only inbound edits and node pushes; retain rebuild fallback for structural changes or failed user operations.
- Keep the existing restart-on-client-disable policy and all custom v3.9.0 behavior.

## v3.9.0

- Backported client-operation three-way settings writes so concurrent renewals,
  traffic updates, and edits to neighbouring clients survive.
- Zeroed traffic before re-enabling quota-disabled users.
- Added durable delivery/replay of client resets to every hosting node and
  scoped MTProto sidecar quota resets to the clients actually reset.
- Resolved inbound resets using the node-side inbound ID.
- Applied depletion checks by client email across attached local inbounds.
- Skipped unchanged node traffic and baseline writes.
- Fixed REALITY host SNI in JSON output, retained external VLESS encryption in
  Clash, defaulted missing VLESS encryption to none, and preserved VMess XHTTP
  parameters on import.
- Preserved the fork's legacy inbound-update API, frontend, subscription display
  policy, HWID, analytics, Pin, routing and QR customizations. This is a custom
  release, not a wholesale upgrade to upstream 3.9.0.
- Grouped scheduled dependency updates and limited their open pull requests.

## v3.8.1

- Added port-conflict validation when enabling an inbound and rejected generated
  Xray configurations with socket bind conflicts before disrupting the running core.
- Restarted Xray only when a hot diff would leave a removed client's live session behind.
- Fixed logger and Telegram bot concurrent-access races.
- Added standard adjacent-window tolerance to both login and settings 2FA checks.
- Stopped empty profile metadata from exposing the subscription URL; explicitly
  configured custom profile URLs continue to work.
- Preserved per-client traffic-reset schedules when toggling clients and processed
  due inbound/client resets concurrently.
- Published and verified SHA-256 sidecars for panel release archives.
- Preserved single-device HWID deletion, added remaining-capacity details to the
  admin device dialog, and added a read-only subscriber HWID status endpoint.
- Corrected the unlimited display-host JSON regression check so the legitimate
  default DNS address is not mistaken for the synthetic informational config.

## v3.8.0

- Hid the always-first subscription display entry when both the client's
  traffic quota and expiry date are unlimited.
- Kept the display entry for clients that have either a traffic limit or an
  expiry date, across RAW, JSON, and Clash subscription outputs.

## v3.7.5

- Fixed per-client destination tracking turning itself back off after it was enabled.
- Made the normalized client row authoritative for the operator's destination-tracking choice, so stale sibling-inbound and node snapshots can no longer overwrite an enabled setting with `false`.
- Persisted explicit destination-tracking changes for clients with or without attached inbounds, while preserving the ability to turn the option off intentionally.
- Added regression coverage for enabling, stale multi-inbound synchronization, explicit disabling, and clients without an inbound.

## v3.7.4

- Simplified the traffic-range controls: the 00:00 option is shown only for the 24-hour report, while the Jalali option is shown only for the 30-day report.
- Replaced the separate current-Jalali-month range with a compact Jalali checkbox that switches the 30-day report to day one of the current Persian month through now.
- Fixed the client usage-alert card in Persian with explicit RTL layout, isolated LTR email/date/number segments, and cleanly separated metadata fields.

## v3.7.3

- Restored the original live dashboard mode as the default traffic-card range, including live chart data, interface counters since boot, and the live-window average.
- Added a dedicated current Jalali-month report from 00:00 on day one of the active Persian month through the current panel time.
- Disabled the midnight toggle for Live mode and fixed it on for the Jalali-month report so the controls always describe the active calculation.

## v3.7.2

- Added selectable 24-hour, 7-day, and 30-day traffic ranges to the dashboard throughput card.
- Added an optional panel-timezone midnight alignment so daily reports can start at 00:00 instead of using a rolling 24-hour window.
- Added persistent, sum-preserving upload/download history with 31-day retention; totals, chart data, and range averages now use the selected interval and survive panel restarts.
- Prevented network-counter resets from producing unsigned overflow spikes in live throughput and traffic history.
- Added the authenticated traffic-history API, API documentation, responsive controls, and translations for every supported panel language.

## v3.7.1

- Selectively integrated the requested stability fixes from official 3x-ui v3.7.0 without replacing the fork's custom client, subscription, analytics, routing, online-attribution, and live-speed features.
- Hardened node synchronization against transient empty snapshots, stale expiry state, accidental client deletion, orphaned clients, disabled-inbound loss, and stale IP data after edits.
- Made traffic maintenance and bulk runtime effects occur only after the database transaction commits; migrations now fail atomically instead of leaving a partially migrated database.
- Added per-client calendar renewal day, independent traffic-reset cycle/day, and maximum automatic-renewal count while preserving legacy interval behavior when the new fields are disabled.
- Added per-client subscription HWID limits, registered-device inspection, deletion of one selected device, and full reset controls.
- Added durable last-subscription-fetch timestamps for client reporting and API consumers.
- Added routing-rule client selection, geosite/geoip browsing, and routing rules loaded from a validated remote URL. PIA account/WireGuard integration was intentionally excluded.
- Hardened Hysteria2 limit enforcement, Hysteria2/TLS subscription generation, fail2ban uncertainty handling, mTLS bundle validation, atomic credential persistence, and live client-certificate reload.
- Preserved user-managed files under `bin/` during panel updates.
- Kept the fork's Pin ordering/filter behavior, Streisand route, exact email-to-inbound online attribution, live inbound speeds, destination analytics, WARP/NordVPN routing, and custom subscription behavior.

## v3.6.29

- Backup downloads now use a consistent temporary SQLite snapshot instead of transferring the live database file directly.
- Fork-only analytics/history tables are excluded only from the downloadable backup; the live panel database and all existing statistics remain untouched.
- The temporary backup is vacuumed and integrity-checked so backup size stays close to upstream 3x-ui while retaining all upstream configuration/state tables.
- Restore/import behavior remains compatible: custom fork tables are recreated empty by the normal database migrations after importing a portable backup.

## v3.6.28

- Removed the generated `?name=` query parameter from normal subscription, JSON subscription, and Clash subscription links.
- Existing custom subscription URLs with stale `name` query parameters are sanitized before being shown, copied, or used in QR/deep-link flows.
- Frontend subscription copy/QR helpers now keep plain subscription URLs and preserve only non-name query parameters.


## v3.6.27
- Client usage details now show all currently online inbounds plus the three most recent previously used inbounds, with the last connection time for each inbound.
- The connected-inbounds panel stays inbound-based and does not expand multiple host/IP/share links for the same inbound.

# Custom changelog

## v3.6.25

- Fixed multi-inbound online attribution: a client is now shown online only on the exact inbound tags observed for that client, rather than combining independent per-email and per-inbound aggregate counters.
- Added live GUID -> email -> inbound-tag reporting and propagation across node chains, with legacy fallback only for older nodes that do not expose precise attribution.
- Reworked the client usage "Hosts" view into "Connected Inbounds" so multiple host/IP choices for one inbound are no longer all presented as used/online.
- Enabled a transient bounded runtime access log when no admin access log is configured; it is parsed in memory every 5 seconds for exact inbound attribution and truncated after ingestion.
- Updated panel, OpenAPI, and destination updater version identifiers to 3.6.25.

## v3.6.24

- Client usage/statistics modal now refreshes automatically every 5 seconds while it remains open.
- The first refresh still runs immediately; later refreshes are silent so the modal does not flash a loading spinner.
- Auto-refresh now updates the complete client insight report (usage totals/chart, IPs, apps, hosts, destinations, anomalies and events) instead of refreshing only the Destinations tab.
- Recursive timeout scheduling prevents background refresh requests from stacking on slow connections.
- Updated panel, OpenAPI, and destination updater version identifiers to 3.6.24.

## v3.6.23

- Added a configurable DNS resolver for generated Xray JSON subscriptions directly in Xray Settings.
- Changed the default generated Xray JSON subscription resolver from 8.8.8.8 to 1.1.1.1.
- Added Cloudflare, Cloudflare DoH, Google, and Quad9 presets while still allowing custom Xray-compatible resolver addresses.
- DNS changes are loaded per subscription request, so they take effect without restarting Xray or the panel.
- Kept raw Shadowsocks `ss://` links standards-compatible: client-side DNS cannot be forced through SIP002 and remains controlled by the importing app.
- Added backend validation, persistence coverage, and a concurrency-safe JSON template clone so changing DNS cannot mutate the shared subscription template.
- Updated panel, OpenAPI, and destination updater version identifiers to 3.6.23.

## v3.6.22

- Replaced wall-clock destination expiration with an exact rolling limit of five distinct one-minute activity buckets per client.
- The sixth activity minute removes only the oldest minute bucket; no timer removes data while the client is offline.
- Destination reports always read the newest five stored buckets independently of the selected 24-hour traffic range.
- Removed destination deletion from both the access-log ingestion timer and the general insight cleanup job.
- Added regression coverage for five buckets, sixth-minute rollover, offline persistence, and reports older than 24 hours.
- Updated the panel, OpenAPI, and destination updater version identifiers to 3.6.22.

## v3.6.21

- Fixed the Go build failure in client destination ingestion by removing the unused `now` local variable.
- Preserved all v3.6.20 live destination, mobile statistics, 24-hour defaults, chart color, and edit shortcut changes.
- Updated the panel, OpenAPI, and destination updater version identifiers to 3.6.21.

## v3.6.20

- Built directly from the v3.6.13 source baseline; v3.6.14 through v3.6.19 were intentionally excluded.
- Preserved the latest real five-minute destination snapshot for up to ten minutes after disconnect.
- Changed destination aggregation to minute buckets and required both client-online state and recent destination activity for the green indicator.
- Added the direct mobile statistics action and removed the duplicate overflow-menu entry.
- Removed the detailed report from Client Information so statistics are loaded only in the dedicated modal.
- Made the previous 24 hours the default across client reports and usage alerts.
- Made download the theme-primary chart series and upload the muted series.
- Added the existing client-edit action to the statistics header, including dashboard-to-client deep linking.

## v3.6.13

- Added the Neo Smart subscription usage-history endpoint for real 24-hour hourly and 30-day daily charts.
- Reused the panel's existing compact traffic rollups instead of adding duplicate history tables or collectors.
- Changed destination tracking to short-lived reporting: stale destinations are automatically removed after 10 minutes.
- Marked destinations seen in the last 2 minutes as active, sorted active rows first, and added background refresh while the destination tab is open.

## v3.6.12

- Added a dedicated **NordVPN** service-routing selector beside the existing `warp` selector.
- NordVPN NordLynx outbounds now use the stable tag `NordVPN` instead of a server-dependent `nord-*` tag.
- Existing legacy `nord-*` outbounds are detected and migrate their routing rules when the NordVPN outbound is reset.
- Renamed the basic WARP routing label to the exact lowercase name `warp`.
- Kept only the tag-triggered release workflow to avoid unrelated failing checks on normal pushes.

## v3.6.11

- Added the complete bundled Google IPv4/IPv6 prefix snapshot from Google's official `goog.json` feed, including `142.250.0.0/15` for addresses such as `142.251.20.113`.
- Added automatic 12-hour Google prefix refreshes from the official Google JSON feed alongside Telegram and Meta updates.
- Provider refresh requests now run concurrently with independent timeouts, so one slow source cannot block the others.
- Bundled Telegram, Meta, and Google ranges are always checked before dynamic data, preventing incomplete refresh responses from removing known classifications.
- Destination reports normalize stored IP formats and reclassify existing `Other` rows immediately with the latest rules.

## v3.6.10

- Fixed stale destination rows remaining classified as `Other` after Telegram/Meta rules were added.
- Destination reports now reclassify stored rows using current domain/CIDR rules.
- Hourly destination upserts now refresh classification metadata.

## v3.6.9

- Added official Telegram IPv4/IPv6 CIDR recognition, including `149.154.160.0/20`.
- Added bundled Meta network prefixes so IP-only Meta traffic is no longer shown as `Other`.
- Added a background prefix updater: Telegram is refreshed from its published CIDR list and Meta prefixes are refreshed from current AS32934/AS63293 announcements.
- Kept domain matches authoritative: Instagram domains remain `Instagram`; IP-only Meta matches are labelled `Instagram / Meta` because Meta shares network ranges between Instagram, Facebook and WhatsApp.
- Added a distinct `network` confidence label in client destination reports.

## v3.6.8

- Added per-client destination tracking, disabled by default for every client.
- Added compact hourly destination aggregates with 14-day retention and bounded raw logging.
- Added service/domain/IP destination reports without storing URLs or content.

## v3.6.7

- Fixed the backend build failure in `ClientInsightService.GetReportForRange` by initializing the panel location before rollup migration uses it.
- Made OpenAPI generation read `internal/config/version`, preventing the CI codegen job from rewriting the committed API version to `3.x`.
- Regenerated the public OpenAPI document for v3.6.7.

## v3.6.6

- Unified all report, history, log, and chart timestamps with the panel-selected calendar and server/Tehran clock offset.
- Added rolling 12-hour and 24-hour client traffic charts with separate hourly upload/download data.
- Reworked top-consumer alerts into a compact text-only dashboard card and placed compact Xray/system uptime beside it.
- Added bounded minute/hour/day traffic rollups so long-range reports use compact summaries instead of unbounded minute records.
- Added hourly insight cleanup, SQLite WAL compaction, and strict small-file limits for panel, Xray, and IP-limit logs.

## v3.6.5

- Added configurable client-usage ranges from 24 hours to 365 days.
- Added a dedicated desktop usage-chart action for every client.
- Added a full client usage modal with upload/download charts, hourly pattern, totals, averages, peak minute/day/hour, IPs, apps, hosts, anomalies, and change history.
- Added a dashboard section for top consumers and abnormal-usage alerts with direct access to each client report.
- Added enriched report totals and a new `/panel/api/clients/usageAlerts` endpoint.

## v3.6.4

Built directly from the custom v3.6.0 source. Versions v3.6.1, v3.6.2, and v3.6.3 are not part of this release history.

- Added subscription maintenance mode for RAW, Xray JSON, and Clash/Mihomo outputs.
  - Notice mode prepends a temporary informational entry while keeping normal configurations.
  - Fallback mode can replace normal configurations with validated emergency links.
- Added durable per-client one-minute traffic buckets, recent IP history, application/OS detection, related Hosts, peak-hour analysis, and renewal/change history.
- Added configurable abnormal-usage detection for sudden traffic spikes, sustained high traffic, and possible subscription sharing.
- Added automatic reactions: alert only, temporary disable, or temporary transfer to a dedicated limited-speed inbound.
- Added cooldowns, history retention, reversible actions, rollback protection, and safeguards against overwriting later manual changes.
- Added a detailed client report endpoint and responsive report UI.
- Added SQLite/PostgreSQL migrations, OpenAPI schemas, Persian/English translations, and regression tests.

## v3.6.0

Based on the official 3x-ui v3.6.0 source while preserving the custom feature set maintained in this repository.

- Kept per-host subscription names, full template variables, presets, and exact fallback behavior.
- Kept per-client link visibility, disabled-host opt-in, per-address headers, and effective host port handling.
- Kept subscription application history with up to three recent applications.
- Kept the single always-first display-only subscription entry.
- Kept scheduled Xray/x-ui restarts, aligned schedules, Tehran/server clock, restart history, and delayed Xray follow-up restart.
- Kept Xray health monitoring and loop protection, disabled by default.
- Kept QR click-to-copy and client-specific subscription profile names.
- Kept WARP routing controls and removed upstream Telegram/documentation/donation shortcuts from the panel UI.
- Updated installer, updater, panel update checks, and releases to `0fariid0/3x-ui`.
- Removed the Docker GitHub Actions workflow.
