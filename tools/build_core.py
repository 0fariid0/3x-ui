#!/usr/bin/env python3
"""Build a pinned upstream core plus the reviewed per-account/source gate."""
from pathlib import Path
import os,sys,json,subprocess,shutil,tempfile
root=Path(__file__).resolve().parent.parent
go=os.environ.get('GO_BINARY','go')
version='v1.260327.1-0.20261222153708-cb0b20ee851d'
os.environ["GOTOOLCHAIN"]="go1.27.5"
meta=json.loads(subprocess.check_output([go,'mod','download','-json','github.com/xtls/xray-core@'+version],cwd=root))
if meta.get('Error'):raise RuntimeError(meta['Error'])
expected='github.com/xtls/xray-core '+version+' '+meta['Sum']
if expected not in (root/'go.sum').read_text().splitlines():raise RuntimeError('Core checksum mismatch')
work=Path(tempfile.mkdtemp(prefix='fara-core-'))
try:
 shutil.copytree(meta['Dir'],work/'src');src=work/'src'
 src.chmod(0o755)
 for p in src.rglob('*'):
  p.chmod(0o755 if p.is_dir() else 0o644)
 shutil.copytree(root/'internal/util/sessiongate',src/'app/stats/sessiongate')
 shutil.copytree(root/'internal/util/outboundcompat',src/'common/outboundcompat')
 p=src/'infra/conf/xray.go';s=p.read_text()
 needle='func (c *OutboundDetourConfig) Build() (*configpb.OutboundHandlerConfig, error) {'
 assert s.count(needle)==1
 s=s.replace('import (','import (\n "github.com/xtls/xray-core/common/outboundcompat"',1)
 s=s.replace(needle,needle+'''
        normalized, compatErr := outboundcompat.Normalize(c.Protocol,c.Settings,c.LegacyMux)
        if compatErr != nil {return nil, compatErr}
        copyConfig := *c
        c = &copyConfig
        c.Settings = normalized
        if c.Protocol=="vmess" || c.Protocol=="vless" {c.LegacyMux=nil}
 ''')
 p.write_text(s)
 for folder in ['dispatcher','command']:
  dst=src/('app/dispatcher' if folder=='dispatcher' else 'app/stats/command')
  for p in (root/'tools/core-overlay'/folder).glob('*.go.template'):shutil.copyfile(p,dst/p.name.removesuffix('.template'))
 p=src/'app/stats/command/command.go';s=p.read_text();needle='RegisterStatsServiceServer(server, ss)';assert s.count(needle)==1;s=s.replace(needle,needle+'\n registerClientIP(server)');p.write_text(s)
 p=src/'app/dispatcher/default.go';s=p.read_text()
 s=s.replace('"github.com/xtls/xray-core/common"','"github.com/xtls/xray-core/common"\n "github.com/xtls/xray-core/app/stats/sessiongate"',1)
 for function in ['Dispatch(ctx context.Context, destination net.Destination) (*buf.Link, error)', 'DispatchLink(ctx context.Context, destination net.Destination, outbound *buf.Link) error']:
  needle='func (d *DefaultDispatcher) '+function+' {';assert s.count(needle)==1;s=s.replace(needle,needle+'\n if !relayMode {ctx=sessiongate.WithStream(ctx)}')
 needle='if p.Stats.UserUplink {'
 assert s.count(needle)==2
 s=s.replace(needle,'meter,releaseMeter:=sessiongate.TrackLocal(user.Email,sessionInbound.Source.Address.String())\n '+needle)
 assert s.count('Counter: c,')==3 and s.count('uplinkCounter, _ = statsManager.GetOrRegisterCounter(name)\n')==1
 for up in ['true','false','false']:
  s=s.replace('Counter: c,','Counter: countLocal(ctx,c,meter,'+up+'),',1)
 s=s.replace('uplinkCounter, _ = statsManager.GetOrRegisterCounter(name)\n','uplinkCounter, _ = statsManager.GetOrRegisterCounter(name)\n if uplinkCounter!=nil {uplinkCounter=countLocal(ctx,uplinkCounter,meter,true)}\n')
 old='''if p.Stats.UserOnline {
			trackOnlineIP(ctx, d.stats, user.Email, sessionInbound.Source.Address.String())
		}'''
 assert s.count(old)==1;s=s.replace(old,'trackClientIP(ctx,d.stats,user.Email,sessionInbound.Source.Address.String(),inboundLink,p.Stats.UserOnline,releaseMeter)')
 old='''if p.Stats.UserOnline {
			trackOnlineIP(ctx, statsManager, user.Email, sessionInbound.Source.Address.String())
		}'''
 assert s.count(old)==1;s=s.replace(old,'trackClientIP(ctx,statsManager,user.Email,sessionInbound.Source.Address.String(),link,p.Stats.UserOnline,releaseMeter)');p.write_text(s)
 p=src/'app/dispatcher/default.go';s=p.read_text()
 needle='type DefaultDispatcher struct {'
 assert s.count(needle)==1;s=s.replace(needle,needle+'\n SiteProbeDirect func() (outbound.Handler,error)')
 needle='inTag := routingLink.GetInboundTag()'
 assert s.count(needle)==1;s=s.replace(needle,needle+'\n probe := isSiteProbe(ctx,ob.Target)\n if !relayMode {if in:=session.InboundFromContext(ctx);in!=nil&&in.User!=nil{sessiongate.BindTarget(ctx,in.User.Email,destination.String())}}')
 needle='errors.LogInfo(ctx, "default route for ", destination)'
 assert s.count(needle)==1;s=s.replace(needle,needle+"""
   if probe && err != common.ErrNoClue {
    common.Close(link.Writer)
    common.Interrupt(link.Reader)
    return
   }
 """)
 old='''		handler = d.ohm.GetDefaultHandler()
'''
 new='''		if probe {
			if d.SiteProbeDirect != nil {
				var err error
				handler, err = d.SiteProbeDirect()
				if err != nil { errors.LogWarning(ctx, "site probe direct fallback unavailable: ",err) }
			}
		} else {
			handler = d.ohm.GetDefaultHandler()
		}
'''
 assert s.count(old)==1;s=s.replace(old,new);p.write_text(s)
 # New core wires dispatcher dependencies in core/xray.go.
 p=src/'core/xray.go';s=p.read_text()
 needle='dispatch.Init(s.Outbound, s.Router, s.Policy, s.Stats, s.FakeDNS)'
 assert s.count(needle)==1
 s=s.replace('import (','import (\n "sync"\n obapi "github.com/xtls/xray-core/app/outbound"\n "github.com/xtls/xray-core/common/serial"',1)
 s=s.replace(needle,needle+'''
        dispatch.SiteProbeDirect = sync.OnceValues(func() (obapi.Handler,error) {
            return outbound.NewHandler(s.Ctx, &OutboundHandlerConfig{Tag:"xui-site-probe-direct",ProxySettings:&serial.TypedMessage{Type:"xray.proxy.freedom.Config"}}, s.Policy, s.Stats, NewOutboundProxy)
        })''')
 p.write_text(s)
 p=src/'proxy/proxy.go';text=p.read_text();needle='func CopyRawConnIfExist(ctx context.Context, readerConn net.Conn, writerConn net.Conn, writer buf.Writer, timer *signal.ActivityTimer, inTimer *signal.ActivityTimer) error {';assert text.count(needle)==1
 text=text.replace('import (','import (\n "github.com/xtls/xray-core/app/stats/sessiongate"',1)
 text=text.replace(needle,needle+'\n if readerConn!=nil {defer sessiongate.AttachTransport(ctx,func(){_ =readerConn.Close()})()}')
 p.write_text(text)
 # Keep the upstream buffer invariant. Reject oversized UDP writes at the codec.
 ss=src/'proxy/shadowsocks'
 p=ss/'config.go';text=p.read_text()
 old='b.Extend(int32(auth.Overhead()))'
 assert text.count(old)==1
 p.write_text(text.replace(old,'''if auth.Overhead() > int(b.Available()) {
		return buf.ErrBufferFull
	}
	'''+old))
 p=ss/'protocol.go';text=p.read_text()
 start=text.index('func EncodeUDPPacket(');end=text.index('func DecodeUDPPacket(',start)
 block=text[start:end]
 assert block.count('buffer.Write(payload)')==1 and block.count('return nil, errors.New')==2
 block=block.replace('return nil, errors.New','buffer.Release()\n\t\treturn nil, errors.New')
 block=block.replace('buffer.Write(payload)', '''if n, err := buffer.Write(payload); err != nil || n != len(payload) {
		buffer.Release()
		return nil, buf.ErrBufferFull
	}''')
 p.write_text(text[:start]+block+text[end:])
 if '--test' in sys.argv:
  shutil.copyfile(root/'tools/core-overlay/udp_capacity_test.go.template',ss/'udp_capacity_test.go')
 env=os.environ.copy();env['CGO_ENABLED']='1' if '--test' in sys.argv else '0'
 if '--test' in sys.argv:subprocess.run([go,'test','-race','./app/stats/sessiongate','./app/stats/command','./app/dispatcher','./proxy/shadowsocks'],cwd=src,env=env,check=True)
 else:
  output=Path(sys.argv[1]).resolve();output.parent.mkdir(parents=True,exist_ok=True)
  shutil.copyfile(src/'LICENSE',output.parent/'LICENSE.xray')
  (output.parent/'CORE_SOURCE.txt').write_text('Xray core '+version+'\n'+meta['Sum']+'\nSource: https://github.com/XTLS/Xray-core/tree/cb0b20ee851d\nFara modifications: https://github.com/0fariid0/3x-ui/tree/v3.9.53/tools/core-overlay\nShared gate source: https://github.com/0fariid0/3x-ui/tree/v3.9.53/internal/util/sessiongate\n')
  subprocess.run([go,'build','-buildvcs=false','-trimpath','-ldflags=-s -w -X github.com/xtls/xray-core/core.build=Fara-3.9.53','-o',str(output),'./main'],cwd=src,env=env,check=True)
finally:shutil.rmtree(work)
