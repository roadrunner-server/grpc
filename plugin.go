// Package grpc implements a gRPC server plugin for RoadRunner that proxies requests to PHP workers.
package grpc

import (
	"context"
	stderr "errors"
	"log/slog"
	"net"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/roadrunner-server/tcplisten"
	"go.opentelemetry.io/otel/propagation"

	jprop "go.opentelemetry.io/contrib/propagators/jaeger"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/roadrunner-server/endure/v2/dep"
	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/grpc/v6/api"
	"github.com/roadrunner-server/grpc/v6/codec"
	"github.com/roadrunner-server/pool/v2/pool"
	"github.com/roadrunner-server/pool/v2/state/process"
	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	grpcreflectv1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	grpcreflectv1alpha "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"

	// Will register via init
	_ "google.golang.org/grpc/encoding/gzip"
)

const (
	pluginName string = "grpc"
	RrMode     string = "RR_MODE"
)

type Tracer interface {
	Tracer() *sdktrace.TracerProvider
}

type Plugin struct {
	mu           *sync.RWMutex
	config       *Config
	gPool        api.Pool
	server       *grpc.Server
	listeners    []net.Listener
	stopped      bool
	rrServer     api.Server
	healthServer *HealthCheckServer

	statsExporter *StatsExporter
	prop          propagation.TextMapPropagator
	tracer        *sdktrace.TracerProvider

	queueSize       prometheus.Gauge
	requestCounter  *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec

	log *slog.Logger

	// interceptors to chain
	interceptors map[string]api.Interceptor

	// registry is the optional protoreg descriptor source backing server reflection
	registry api.Registry
}

// needed to register our codec only once. Double registration will cause panic.
func init() {
	encoding.RegisterCodec(&codec.Codec{
		Base: encoding.GetCodecV2(codec.Name),
	})
}

func (p *Plugin) Init(cfg api.Configurer, log api.Logger, server api.Server) error {
	const op = errors.Op("grpc_plugin_init")

	if !cfg.Has(pluginName) {
		return errors.E(errors.Disabled)
	}

	err := cfg.UnmarshalKey(pluginName, &p.config)
	if err != nil {
		return errors.E(op, err)
	}
	err = p.config.InitDefaults()
	if err != nil {
		return errors.E(op, err)
	}

	p.rrServer = server

	// worker's GRPC mode
	if p.config.Env == nil {
		p.config.Env = make(map[string]string)
	}
	p.config.Env[RrMode] = pluginName

	p.log = log.NamedLogger(pluginName)
	p.mu = &sync.RWMutex{}
	p.statsExporter = newStatsExporter(p)

	// metrics
	p.queueSize = prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "requests_queue",
		Help:      "Total number of queued requests.",
	})

	p.requestCounter = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "request_total",
		Help:      "Total number of GRPC requests processed after the server restarted, including their status codes.",
	}, []string{"grpc_method", "status_code"})

	p.requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: namespace,
			Name:      "request_duration_seconds",
			Help:      "GRPC request duration.",
		},
		[]string{"grpc_method"},
	)

	p.prop = propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}, jprop.Jaeger{})
	p.tracer = sdktrace.NewTracerProvider()
	p.interceptors = make(map[string]api.Interceptor)

	return nil
}

func (p *Plugin) Serve() chan error {
	const op = errors.Op("grpc_plugin_serve")
	errCh := make(chan error, 1)

	p.mu.Lock()
	defer p.mu.Unlock()

	// NewPool returns a concrete *static_pool.Pool; on error it is a nil
	// pointer. Assigning it directly to the api.Pool interface field would
	// produce a non-nil interface wrapping a nil pointer, so Stop's
	// `p.gPool != nil` guard would pass and Destroy would panic. Assign the
	// interface only after a successful NewPool.
	gPool, err := p.rrServer.NewPool(context.Background(), &pool.Config{
		Debug:           p.config.GrpcPool.Debug,
		Command:         p.config.GrpcPool.Command,
		NumWorkers:      p.config.GrpcPool.NumWorkers,
		MaxJobs:         p.config.GrpcPool.MaxJobs,
		AllocateTimeout: p.config.GrpcPool.AllocateTimeout,
		DestroyTimeout:  p.config.GrpcPool.DestroyTimeout,
		Supervisor:      p.config.GrpcPool.Supervisor,
	}, p.config.Env, nil)
	if err != nil {
		errCh <- errors.E(op, err)
		return errCh
	}
	p.gPool = gPool

	p.server, err = p.createGRPCserver(p.interceptors)
	if err != nil {
		errCh <- errors.E(op, err)
		return errCh
	}

	listeners, err := tcplisten.CreateListenersWithOptions(p.config.Listen.Slice(), p.config.UnixSocket)
	if err != nil {
		errCh <- errors.E(op, err)
		return errCh
	}
	if p.stopped {
		closeListeners(listeners)
		return errCh
	}
	p.listeners = listeners

	p.healthServer = NewHeathServer(p, p.log)
	p.healthServer.RegisterServer(p.server)

	p.registerReflection()

	go func() {
		p.log.Info("grpc server was started", "address", p.config.Listen)

		p.healthServer.SetServingStatus(grpc_health_v1.HealthCheckResponse_SERVING)

		var (
			wg       sync.WaitGroup
			errMu    sync.Mutex
			firstErr error
		)
		for _, l := range listeners {
			wg.Go(func() {
				if errS := p.server.Serve(l); errS != nil && !stderr.Is(errS, grpc.ErrServerStopped) {
					errMu.Lock()
					if firstErr == nil {
						firstErr = errors.E(op, errS)
					}
					errMu.Unlock()
					p.server.Stop()
				}
			})
		}
		wg.Wait()
		p.healthServer.Shutdown()

		if firstErr != nil {
			p.log.Error("grpc server was stopped", "error", firstErr)
			errCh <- firstErr
		}
	}()

	return errCh
}

func closeListeners(listeners []net.Listener) {
	for _, l := range listeners {
		_ = l.Close()
	}
}

// registerReflection enables gRPC server reflection on p.server. When the
// protoreg plugin provided a descriptor registry, reflection serves the full
// file/service/method descriptors for the dynamically proxied services using
// that registry as the resolver; otherwise it falls back to the global protobuf
// registry, which only exposes service/method names for the proxies.
func (p *Plugin) registerReflection() {
	if p.registry == nil {
		reflection.Register(p.server)
		return
	}

	opts := reflection.ServerOptions{
		Services:           p.server,
		DescriptorResolver: p.registry.Registry(),
	}

	// Register both v1 and v1alpha so older reflection clients keep working,
	// mirroring reflection.Register's default behavior.
	grpcreflectv1.RegisterServerReflectionServer(p.server, reflection.NewServerV1(opts))
	grpcreflectv1alpha.RegisterServerReflectionServer(p.server, reflection.NewServer(opts))
}

func (p *Plugin) Stop(ctx context.Context) error {
	finCh := make(chan struct{}, 1)
	go func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.stopped = true

		if p.healthServer != nil {
			p.healthServer.SetServingStatus(grpc_health_v1.HealthCheckResponse_NOT_SERVING)
		}

		if p.server != nil {
			p.server.GracefulStop()
		}

		closeListeners(p.listeners)
		p.listeners = nil

		if p.healthServer != nil {
			p.healthServer.Shutdown()
		}

		if p.gPool != nil {
			p.gPool.Destroy(ctx)
		}

		finCh <- struct{}{}
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-finCh:
		return nil
	}
}

func (p *Plugin) Name() string {
	return pluginName
}

func (p *Plugin) Reset() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.healthServer.SetServingStatus(grpc_health_v1.HealthCheckResponse_NOT_SERVING)
	defer p.healthServer.SetServingStatus(grpc_health_v1.HealthCheckResponse_SERVING)

	const op = errors.Op("grpc_plugin_reset")
	p.log.Info("reset signal was received")
	// destroy old pool
	err := p.gPool.Reset(context.Background())
	if err != nil {
		return errors.E(op, err)
	}
	p.log.Info("plugin was successfully reset")

	return nil
}

func (p *Plugin) Workers() []*process.State {
	p.mu.RLock()
	defer p.mu.RUnlock()

	workers := p.gPool.Workers()

	ps := make([]*process.State, 0, len(workers))
	for i := range workers {
		state, err := process.WorkerProcessState(workers[i])
		if err != nil {
			return nil
		}
		ps = append(ps, state)
	}

	return ps
}

// Collects collecting grpc interceptors
func (p *Plugin) Collects() []*dep.In {
	return []*dep.In{
		dep.Fits(func(pp any) {
			interceptor := pp.(api.Interceptor)
			// just to be safe
			p.mu.Lock()
			p.interceptors[interceptor.Name()] = interceptor
			p.mu.Unlock()
		}, (*api.Interceptor)(nil)),
		dep.Fits(func(pp any) {
			p.tracer = pp.(Tracer).Tracer()
		}, (*Tracer)(nil)),
		dep.Fits(func(pp any) {
			p.registry = pp.(api.Registry)
		}, (*api.Registry)(nil)),
	}
}
