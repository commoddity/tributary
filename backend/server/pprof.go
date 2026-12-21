package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
	"time"

	"github.com/commoddity/tributary/backend/logx"
)

const pprofDefaultListen = "127.0.0.1:6060"

type pprofProfile string

const (
	pprofProfileIndex        pprofProfile = "index"
	pprofProfileCmdline      pprofProfile = "cmdline"
	pprofProfileProfile      pprofProfile = "profile"
	pprofProfileSymbol       pprofProfile = "symbol"
	pprofProfileTrace        pprofProfile = "trace"
	pprofProfileGoroutine    pprofProfile = "goroutine"
	pprofProfileHeap         pprofProfile = "heap"
	pprofProfileAllocs       pprofProfile = "allocs"
	pprofProfileBlock        pprofProfile = "block"
	pprofProfileMutex        pprofProfile = "mutex"
	pprofProfileThreadCreate pprofProfile = "threadcreate"
)

var pprofHandlers = map[string]http.HandlerFunc{
	string(pprofProfileIndex):        pprof.Index,
	string(pprofProfileCmdline):      pprof.Cmdline,
	string(pprofProfileProfile):      pprof.Profile,
	string(pprofProfileSymbol):       pprof.Symbol,
	string(pprofProfileTrace):        pprof.Trace,
	string(pprofProfileGoroutine):    pprof.Handler(string(pprofProfileGoroutine)).ServeHTTP,
	string(pprofProfileHeap):         pprof.Handler(string(pprofProfileHeap)).ServeHTTP,
	string(pprofProfileAllocs):       pprof.Handler(string(pprofProfileAllocs)).ServeHTTP,
	string(pprofProfileBlock):        pprof.Handler(string(pprofProfileBlock)).ServeHTTP,
	string(pprofProfileMutex):        pprof.Handler(string(pprofProfileMutex)).ServeHTTP,
	string(pprofProfileThreadCreate): pprof.Handler(string(pprofProfileThreadCreate)).ServeHTTP,
}

// PprofHandler returns the profiling routes, kept off the product mux and outside
// the auth/OpenAPI contract. Callers only mount it when the profiling flag is on.
func PprofHandler() http.Handler {
	mux := http.NewServeMux()
	for name, h := range pprofHandlers {
		mux.HandleFunc("/debug/pprof/"+name, h)
	}
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	return mux
}

// StartPprof listens on addr and serves PprofHandler until ctx is done. The
// default is loopback; an explicit non-loopback address is allowed only through
// the opt-in --pprof-addr flag so the operator controls container forwarding.
func StartPprof(ctx context.Context, addr string, handler slog.Handler) error {
	if addr == "" {
		addr = pprofDefaultListen
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return fmt.Errorf("server: pprof listen: %w", err)
	}
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("server: pprof listen: %w", err)
	}
	srv := &http.Server{Handler: PprofHandler(), ReadHeaderTimeout: 5 * time.Second}
	log := logx.WithComponent(handler, "pprof")
	log.Info("listen", "outcome", "success", "addr", ln.Addr().String())
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Error("serve", "outcome", "error", "operation", "serve", "error_class", fmt.Sprintf("%T", err), "error", err.Error())
		}
	}()
	return nil
}
