package androidproxy

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/elazarl/goproxy"
	"github.com/elazarl/goproxy/ext/auth"
	"github.com/fatedier/frp/cmd/frplib/sub"
	"github.com/fatedier/frp/pkg/util/system"
	"github.com/fatedier/frp/pkg/util/version"
)

func main() {
	system.EnableCompatibilityMode()
	sub.Execute()
}

type Frp struct {
}

func (frp *Frp) GetVersion() string {
	return version.Full()
}

func (frp *Frp) RunContent(uid string, cfgContent string) error {
	go func() {
		_, _ = sub.RunClientByContent(uid, cfgContent)
	}()
	return nil
}

func (frp *Frp) Close(uid string) bool {
	return sub.Close(uid)
}

func (frp *Frp) GetUids() string {
	uids := sub.GetUids()
	return strings.Join(uids, ",")
}

func (frp *Frp) IsRunning(uid string) bool {
	return sub.IsRunning(uid)
}

type Proxy struct {
	mu      sync.Mutex
	server  *http.Server
	ln      net.Listener
	running bool
	addr    string
	debug   bool
}

func (p *Proxy) Debug() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.debug = true
}

func (p *Proxy) Start(listenAddr, user, pass string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return p.addr, nil
	}

	proxy := goproxy.NewProxyHttpServer()
	proxy.Verbose = p.debug

	if user != "" && pass != "" {
		username := user
		password := pass
		auth.ProxyBasic(proxy, "Proxy-Auth", func(user, pass string) bool {
			return user == username && pass == password
		})
	}

	proxy.OnRequest().DoFunc(func(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
		if p.debug {
			ctx.Logf("拦截请求, %s\n", req.URL.Path)
		}
		return req, nil
	})
	proxy.OnResponse().DoFunc(func(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
		if p.debug {
			ctx.Logf("拦截响应, %s, %s\n", resp.Request.URL.Path, resp.Status)
		}
		return resp
	})

	l, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return "", err
	}

	srv := &http.Server{
		Handler:           proxy,
		ReadHeaderTimeout: 10 * time.Second,
	}

	p.ln = l
	p.server = srv
	p.addr = p.ln.Addr().String()
	p.running = true

	go func() {
		_ = srv.Serve(p.ln)
		p.mu.Lock()
		defer p.mu.Unlock()
		p.running = false
		p.addr = ""
		p.server = nil
		p.ln = nil
	}()

	return p.addr, nil
}

func (p *Proxy) Stop() error {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return nil
	}

	srv := p.server
	l := p.ln
	p.running = false
	p.mu.Unlock()

	if srv == nil {
		if l != nil {
			_ = l.Close()
		}
		p.mu.Lock()
		p.server = nil
		p.ln = nil
		p.addr = ""
		p.mu.Unlock()
		return errors.New("server not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := srv.Shutdown(ctx)

	if l != nil {
		_ = l.Close()
	}

	p.mu.Lock()
	p.server = nil
	p.ln = nil
	p.addr = ""
	p.running = false
	p.mu.Unlock()

	return err
}

func (p *Proxy) IsRunning() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running
}

func (p *Proxy) Addr() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.addr
}

func Version() string {
	return "1.0.0"
}

func Author() string {
	return "smalls"
}
