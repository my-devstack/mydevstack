package application

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/adapters/github"
	httphandlers "github.com/my-devstack/mydevstack/pkg/proxy/internal/adapters/http"
	mcpadapter "github.com/my-devstack/mydevstack/pkg/proxy/internal/adapters/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/cache"
	configloader "github.com/my-devstack/mydevstack/pkg/proxy/internal/config"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/proxy"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/version"
	"golang.org/x/sync/errgroup"
)

type Container struct {
	Config    *configloader.Config
	Handler   *httphandlers.ProxyHandler
	MCPServer *mcpadapter.Server
	Wg        *errgroup.Group
	ctx       context.Context
}

func NewContainer(ctx context.Context, wg *errgroup.Group, cfg *configloader.Config) (*Container, error) {
	svc := proxy.NewProxyService(cfg, ctx)
	// Initialize adapters with default region
	if err := svc.SetServices(); err != nil {
		return nil, err
	}

	// Create version service and start scheduler
	c := cache.New()
	gh := github.NewClient()
	versionSvc := version.NewVersionService(c, gh, cfg.GitHubRepo)
	handler := httphandlers.NewProxyHandler(ctx, svc, versionSvc)

	// MCP service registry + adapter (tools delegate only to internal/mcp)
	mcpRegistry := mcpservice.NewRegistry(cfg.ReadOnlyMode)
	if err := mcpservice.RegisterS3(mcpRegistry, svc); err != nil {
		return nil, fmt.Errorf("register S3 MCP tools: %w", err)
	}
	mcpServer := mcpadapter.NewServer(mcpRegistry)
	if err := mcpadapter.RegisterS3Tools(mcpServer); err != nil {
		return nil, fmt.Errorf("register S3 MCP adapter tools: %w", err)
	}

	return &Container{
		Config:    cfg,
		Handler:   handler,
		MCPServer: mcpServer,
		ctx:       ctx,
		Wg:        wg,
	}, nil
}

// RunMCP starts the MCP Streamable HTTP server when enabled and shuts it down
// gracefully when the container context is cancelled. Bind failures propagate
// through the errgroup so the process exits instead of running half-started.
// A context cancelled before the MCP server binds exits without starting it.
func (c *Container) RunMCP() {
	addr := c.Config.MCP.Host
	server := c.MCPServer
	c.Wg.Go(func() error {
		log.Printf("MCP server starting on http://%s%s", addr, mcpadapter.EndpointPath)
		if err := server.Run(c.ctx, addr); err != nil {
			log.Printf("mcp server stopped with error: %v", err)
			return err
		}
		log.Println("mcp server stopped")
		return nil
	})
}

// RunMCPIfEnabled starts the MCP server only when MCP_ENABLED is true.
// It reports whether the MCP server was started.
func (c *Container) RunMCPIfEnabled() bool {
	if !c.Config.MCP.Enabled {
		log.Print("MCP server disabled (MCP_ENABLED=false)")
		return false
	}
	log.Printf("MCP server: http://%s%s (Streamable HTTP)", c.Config.MCP.Host, mcpadapter.EndpointPath)
	c.RunMCP()
	return true
}

func (c *Container) RunServer(address string) {
	r := c.setupRoutes()
	server := &http.Server{
		Addr:    address,
		Handler: r,
	}
	c.Wg.Go(func() error {
		log.Printf("http server started")
		if err := server.ListenAndServe(); err != nil {
			if err == http.ErrServerClosed {
				return nil
			}
			log.Printf("http server stopped with error: %v", err)
			return err
		}
		return nil
	})

	c.Wg.Go(func() error {
		<-c.ctx.Done()
		log.Println("shutting down gracefully http server")
		ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctxTimeout); err != nil {
			log.Printf("error shutting server down %v", err)
			return err
		}
		return nil
	})
}

func (c *Container) RunScheduler(checkHours int) {
	interval := time.Duration(checkHours) * time.Hour
	ticker := time.NewTicker(interval)
	log.Printf("[Version] Starting version check scheduler every %d hours", checkHours)

	// Run the scheduler loop in the errgroup so it's tracked for errors/panics.
	c.Wg.Go(func() error {
		defer ticker.Stop()
		c.Handler.VersionSvc.StartScheduler(c.ctx, ticker)
		return nil
	})

	// Listen for context cancellation to stop the scheduler.
	c.Wg.Go(func() error {
		<-c.ctx.Done()
		log.Println("shutting down gracefully scheduler")
		c.Handler.VersionSvc.Stop()
		return nil
	})
}

func (c *Container) setupRoutes() http.Handler {
	return BuildRouter(c.Config, c.Handler)
}

// BuildRouter constructs the proxy HTTP router from the config and handler.
// It is shared between production setup (setupRoutes) and tests (e.g. the
// OpenAPI/router parity test), so tests exercise the real route set.
func BuildRouter(cfg *configloader.Config, handler *httphandlers.ProxyHandler) chi.Router {
	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH, HEAD")
			w.Header().Set("Access-Control-Allow-Headers",
				"Content-Type, Authorization, X-Requested-With, "+
					"X-Amz-Date, X-Amz-Security-Token, X-Api-Key, "+
					"x-amz-content-sha256, x-amz-target, x-amz-user-agent, "+
					"x-amz-id-2, x-amz-request-id, Accept, Accept-Encoding, "+
					"Content-Length, Host, User-Agent, "+
					"x-amz-invocation-type, x-amz-log-type, x-amz-client-context, "+
					"amz-sdk-request, amz-sdk-invocation-id, amz-content-sha256, "+
					"X-Mock-Signature")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	// Apply read-only middleware after CORS
	r.Use(readOnlyMiddleware(cfg))

	// Route table comes from the generated OpenAPI chi server (single source
	// of truth, including /health and /proxy/region).
	handler.RegisterGeneratedRoutes(r)
	return r
}
