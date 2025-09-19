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
	_ "golang.org/x/mobile/bind"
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

//type Caller struct {
//	debug bool
//	pass  string
//	mu    sync.Mutex
//	srv   *http.Server
//}
//
//func (c *Caller) Debug() {
//	c.mu.Lock()
//	defer c.mu.Unlock()
//	c.debug = true
//}
//
//func (c *Caller) Start(listenAddr, pass string) (string, error) {
//	c.pass = pass
//
//	tr, _ := NewSpoofedRoundTripper(
//		tlsclient.WithRandomTLSExtensionOrder(),
//		tlsclient.WithDisableIPV6(),
//		tlsclient.WithClientProfile(profiles.Chrome_133_PSK),
//		tlsclient.WithTimeoutSeconds(10),
//		tlsclient.WithTransportOptions(&tlsclient.TransportOptions{
//			DisableKeepAlives:  true,
//			DisableCompression: true,
//		}),
//	)
//	coreCaller.DefaultHttpClient = &http.Client{
//		CheckRedirect: func(req *http.Request, via []*http.Request) error {
//			return http.ErrUseLastResponse
//		},
//		Transport: tr,
//		Timeout:   10 * time.Second,
//	}
//
//	gin.SetMode(gin.ReleaseMode)
//	s := gin.New()
//	if c.debug {
//		gin.SetMode(gin.DebugMode)
//		s.Use(gin.Logger())
//	}
//
//	s.Use(gin.Recovery())
//	s.NoRoute(c.noHandle)
//	s.NoMethod(c.noHandle)
//	s.GET("/", c.index)
//	s.POST("/call", c.caller)
//
//	srv := &http.Server{
//		Addr:    listenAddr,
//		Handler: s,
//	}
//	c.srv = srv
//	go func() {
//		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
//			log.Printf("listen: %s\n", err)
//		}
//	}()
//
//	return listenAddr, nil
//}
//
//func (c *Caller) Stop() error {
//	c.mu.Lock()
//	defer c.mu.Unlock()
//
//	if c.srv == nil {
//		return nil
//	}
//
//	srv := c.srv
//	c.srv = nil
//
//	if srv == nil {
//		c.mu.Lock()
//		c.srv = nil
//		c.mu.Unlock()
//		return errors.New("server not initialized")
//	}
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//
//	return srv.Shutdown(ctx)
//}
//
//func (c *Caller) IsRunning() bool {
//	c.mu.Lock()
//	defer c.mu.Unlock()
//	return c.srv != nil
//}
//
//func (c *Caller) index(ctx *gin.Context) {
//	ctx.String(http.StatusOK, "nw smalls caller\nok")
//}
//
//func (c *Caller) noHandle(ctx *gin.Context) {
//	ctx.String(http.StatusNotFound, "not found")
//}
//
//func (c *Caller) caller(ctx *gin.Context) {
//	if len(c.pass) > 0 {
//		pass := ctx.Query("pwd")
//		if pass != c.pass {
//			ctx.String(http.StatusUnauthorized, "unauthorized")
//			return
//		}
//	}
//	coreCaller.ServerWithInterceptor(ctx.Writer, ctx.Request, c)
//}
//
//func (c *Caller) OnBefore(req *http.Request) (*http.Request, error) {
//	origin := req.Header.Clone()
//	hr := http.Header{}
//	for k := range origin {
//		hr[strings.ToLower(k)] = origin[k]
//	}
//	req.Header = hr
//
//	if c.debug {
//		log.Printf("[OnBefore] method: %s, url: %s, header: %+v", req.Method, req.URL.String(), req.Header)
//	}
//	return req, nil
//}
//
//func (c *Caller) OnAfter(resp *http.Response) (*http.Response, error) {
//	if c.debug {
//		log.Printf("[OnAfter] method: %s, url: %s, header: %+v", resp.Request.Method, resp.Request.URL.String(), resp.Request.Header)
//		log.Printf("[OnAfter] proto: %s, code: %d, header: %+v", resp.Proto, resp.StatusCode, resp.Header)
//	}
//	return resp, nil
//}

func Version() string {
	return "1.0.0"
}

func Author() string {
	return "smalls"
}
