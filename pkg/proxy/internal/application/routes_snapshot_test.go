package application

import (
	"context"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

var updateRouteSnapshot = flag.Bool("update-route-snapshot", false,
	"rewrite testdata/route_snapshot.txt from the current BuildRouter output")

// walkRouteSet collects every method+pattern registered on the router as
// sorted "METHOD pattern" lines.
func walkRouteSet(t *testing.T, r chi.Routes) []string {
	t.Helper()
	var out []string
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		out = append(out, method+" "+route)
		return nil
	})
	require.NoError(t, err)
	sort.Strings(out)
	return out
}

func buildTestRouter(t *testing.T) chi.Router {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	wg, ctx := errgroup.WithContext(ctx)
	container, err := NewContainer(ctx, wg, testConfig())
	require.NoError(t, err)
	return BuildRouter(container.Config, container.Handler)
}

// TestBuildRouterSnapshot asserts the production route set matches the checked-in
// snapshot, proving the BuildRouter extraction did not change any route.
// Regenerate intentionally with: go test ./pkg/proxy/internal/application -run TestBuildRouterSnapshot -update-route-snapshot
func TestBuildRouterSnapshot(t *testing.T) {
	r := buildTestRouter(t)
	got := walkRouteSet(t, r)
	require.NotEmpty(t, got)

	snapshotPath := filepath.Join("testdata", "route_snapshot.txt")
	if *updateRouteSnapshot {
		require.NoError(t, os.WriteFile(snapshotPath, []byte(strings.Join(got, "\n")+"\n"), 0o644))
	}

	wantBytes, err := os.ReadFile(snapshotPath)
	require.NoError(t, err, "missing route snapshot; regenerate with -update-route-snapshot")
	want := strings.Split(strings.TrimSpace(string(wantBytes)), "\n")

	require.Equal(t, want, got, "router route set changed; regenerate snapshot only if intentional")
}

// TestSetupRoutesMatchesBuildRouter verifies setupRoutes delegates to the shared
// BuildRouter seam (same route set).
func TestSetupRoutesMatchesBuildRouter(t *testing.T) {
	container, err := func() (*Container, error) {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		wg, ctx := errgroup.WithContext(ctx)
		return NewContainer(ctx, wg, testConfig())
	}()
	require.NoError(t, err)

	want := walkRouteSet(t, BuildRouter(container.Config, container.Handler))
	gotHandler := container.setupRoutes()
	require.NotNil(t, gotHandler)
	routes, ok := gotHandler.(chi.Routes)
	require.True(t, ok, "setupRoutes must return a chi router")
	got := walkRouteSet(t, routes)
	require.Equal(t, want, got)
}
