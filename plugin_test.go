package grpc

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/roadrunner-server/pool/v2/pool"
	staticPool "github.com/roadrunner-server/pool/v2/pool/static_pool"
	"github.com/roadrunner-server/tcplisten"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubServer struct{}

func (stubServer) NewPool(
	context.Context,
	*pool.Config,
	map[string]string,
	*slog.Logger,
) (*staticPool.Pool, error) {
	return nil, nil
}

type stubConfigurer struct {
	cfg *Config
}

func (c stubConfigurer) Has(name string) bool { return name == pluginName }
func (c stubConfigurer) Experimental() bool   { return false }

func (c stubConfigurer) UnmarshalKey(_ string, out any) error {
	dst, ok := out.(**Config)
	if !ok {
		return errors.New("unexpected destination")
	}
	*dst = c.cfg
	return nil
}

type stubLogger struct{}

func (stubLogger) NamedLogger(string) *slog.Logger { return slog.New(slog.DiscardHandler) }

func TestServeAfterStopReturnsImmediately(t *testing.T) {
	p := &Plugin{
		mu:  &sync.RWMutex{},
		log: slog.New(slog.DiscardHandler),
	}
	require.NoError(t, p.Stop(t.Context()))

	errCh := p.Serve()
	assert.Empty(t, errCh)

	p.mu.RLock()
	listeners := p.listeners
	p.mu.RUnlock()
	assert.Nil(t, listeners)
}

func TestServeListenerErrorReportsAndStopsServer(t *testing.T) {
	p := &Plugin{}
	require.NoError(t, p.Init(
		stubConfigurer{cfg: &Config{Listen: tcplisten.NewAddresses("127.0.0.1:0", "127.0.0.1:0")}},
		stubLogger{},
		stubServer{},
	))

	errCh := p.Serve()
	t.Cleanup(func() { _ = p.Stop(context.Background()) })

	p.mu.RLock()
	require.Len(t, p.listeners, 2)
	first := p.listeners[0]
	p.mu.RUnlock()

	require.NoError(t, first.Close())

	select {
	case serveErr := <-errCh:
		require.Error(t, serveErr)
	case <-time.After(5 * time.Second):
		t.Fatal("expected listener error from Serve")
	}

	require.NoError(t, p.Stop(t.Context()))
}
