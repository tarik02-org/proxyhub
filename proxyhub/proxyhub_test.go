package proxyhub

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/elazarl/goproxy"
	"github.com/tarik02/proxyhub/logging"
	"github.com/tarik02/proxyhub/socks"
	"go.uber.org/zap"
	"golang.org/x/net/proxy"
)

func TestProxyHandlerReleasesConnectionsAfterHTTPRequest(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(logging.WithLogger(context.Background(), zap.NewNop()))
	defer cancel()

	hub := New(ctx)
	defer hub.Close()
	hub.ValidateAPIToken = func(token string) bool { return token == "token" }

	node := joinTestProxy(t, ctx, hub, "proxy-1")
	go func() {
		server := &socks.Socks5Server{Dialer: proxy.Direct}
		for {
			stream, err := node.AcceptStreamWithContext(ctx)
			if err != nil {
				return
			}
			go func() { _ = server.ServeConn(ctx, stream) }()
		}
	}()

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "hello")
	}))
	defer target.Close()

	httpProxy := goproxy.NewProxyHttpServer()
	httpProxy.OnRequest().DoFunc(hub.ProxyHandler())
	hubServer := httptest.NewServer(httpProxy)
	defer hubServer.Close()

	proxyURL, err := url.Parse(hubServer.URL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	proxyURL.User = url.UserPassword("proxy-1", "token")

	transport := &http.Transport{Proxy: http.ProxyURL(proxyURL)}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport}

	for range 5 {
		res, err := client.Get(strings.Replace(target.URL, "127.0.0.1", "localhost", 1))
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		body, err := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if err != nil || string(body) != "hello" {
			t.Fatalf("body = %q, error = %v, want %q", body, err, "hello")
		}
	}

	deadline := time.Now().Add(5 * time.Second)
	for node.NumStreams() > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("%d streams to the node are still open after all requests finished", node.NumStreams())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
