package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/my-devstack/mydevstack/pkg/proxy/internal/ports"
	mcpservice "github.com/my-devstack/mydevstack/pkg/proxy/internal/mcp"
	mockports "github.com/my-devstack/mydevstack/pkg/proxy/mocks/ports"
	"github.com/stretchr/testify/mock"
	"gopkg.in/yaml.v3"
)

type fakeProxy struct {
	ports.ProxyService
	s3 ports.S3Port
}

func (f *fakeProxy) S3() ports.S3Port { return f.s3 }

func newTestServer(t *testing.T, readOnly bool) (*Server, *mockports.S3Port) {
	t.Helper()
	s3port := mockports.NewS3Port(t)
	reg := mcpservice.NewRegistry(readOnly)
	if err := mcpservice.RegisterS3(reg, &fakeProxy{s3: s3port}); err != nil {
		t.Fatalf("RegisterS3() error = %v", err)
	}
	srv := NewServer(reg)
	if err := RegisterS3Tools(srv); err != nil {
		t.Fatalf("RegisterS3Tools() error = %v", err)
	}
	return srv, s3port
}

type s3SpecDoc struct {
	Paths map[string]map[string]struct {
		OperationID string `yaml:"operationId"`
	} `yaml:"paths"`
}

func specOperationIDs(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("../../../../../pkg/api/services/s3.yaml")
	if err != nil {
		t.Fatalf("read s3.yaml: %v", err)
	}
	var doc s3SpecDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse s3.yaml: %v", err)
	}
	var ops []string
	for _, methods := range doc.Paths {
		for _, op := range methods {
			if op.OperationID != "" {
				ops = append(ops, op.OperationID)
			}
		}
	}
	return ops
}

func TestRegisterS3Tools_Coverage(t *testing.T) {
	srv, _ := newTestServer(t, false)

	ops := specOperationIDs(t)
	if len(ops) != 27 {
		t.Fatalf("s3.yaml operationIds = %d, want 27", len(ops))
	}
	names := srv.ToolNames()
	if len(names) != len(ops) {
		t.Fatalf("registered tools = %d (%v), want %d", len(names), names, len(ops))
	}
	seen := make(map[string]int, len(names))
	for _, n := range names {
		seen[n]++
		if seen[n] > 1 {
			t.Errorf("duplicate tool name %q", n)
		}
		if !strings.HasPrefix(n, "s3_") {
			t.Errorf("tool %q missing s3_ prefix", n)
		}
	}
	for _, op := range ops {
		want := mcpservice.NamespacedToolName("s3", op)
		if seen[want] != 1 {
			t.Errorf("operationId %q -> tool %q registered %d times, want 1", op, want, seen[want])
		}
	}

	byName := make(map[string]mcplib.Tool, len(names))
	for _, tool := range srv.Tools() {
		byName[tool.Name] = tool
	}
	readOnlyOps := []string{
		"listBuckets", "headBucket", "listObjectsV2", "getObject", "headObject",
		"listObjectVersions", "presignGetObject", "getBucketVersioning",
		"getBucketEncryption", "getBucketTagging", "getBucketPolicy",
		"getPublicAccessBlock", "getBucketNotificationConfiguration",
		"getBucketLifecycleConfiguration",
	}
	for _, op := range readOnlyOps {
		tool := byName[mcpservice.NamespacedToolName("s3", op)]
		if tool.Annotations.ReadOnlyHint == nil || !*tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s ReadOnlyHint should be true", tool.Name)
		}
		if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
			t.Errorf("tool %s DestructiveHint should be false", tool.Name)
		}
	}
	mutatingOps := []string{
		"createBucket", "deleteBucket", "putObject", "deleteObject", "presignPutObject",
		"putBucketVersioning", "putBucketEncryption", "putBucketTagging", "putBucketPolicy",
		"putPublicAccessBlock", "putBucketNotificationConfiguration",
		"putBucketLifecycleConfiguration", "deleteBucketLifecycleConfiguration",
	}
	for _, op := range mutatingOps {
		tool := byName[mcpservice.NamespacedToolName("s3", op)]
		if tool.Annotations.ReadOnlyHint == nil || *tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %s ReadOnlyHint should be false", tool.Name)
		}
	}
	for _, op := range []string{"deleteBucket", "deleteObject", "deleteBucketLifecycleConfiguration"} {
		tool := byName[mcpservice.NamespacedToolName("s3", op)]
		if tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
			t.Errorf("tool %s DestructiveHint should be true", tool.Name)
		}
	}
	for _, tool := range byName {
		if tool.Description == "" {
			t.Errorf("tool %s missing description", tool.Name)
		}
		if tool.InputSchema.Type != "object" {
			t.Errorf("tool %s input schema type = %q, want object", tool.Name, tool.InputSchema.Type)
		}
	}

	assertRequired(t, byName["s3_create_bucket"], "bucket")
	if !hasProperty(byName["s3_create_bucket"], "region") {
		t.Error("s3_create_bucket missing region property")
	}
	assertRequired(t, byName["s3_put_object"], "bucket", "key", "body")
	if !hasProperty(byName["s3_put_object"], "metadata") {
		t.Error("s3_put_object missing metadata property")
	}
	assertRequired(t, byName["s3_list_objects_v2"], "bucket")
	if !hasProperty(byName["s3_list_objects_v2"], "maxKeys") {
		t.Error("s3_list_objects_v2 missing maxKeys property")
	}
	assertRequired(t, byName["s3_put_bucket_tagging"], "bucket", "tags")
	assertRequired(t, byName["s3_put_bucket_policy"], "bucket", "policy")
	assertRequired(t, byName["s3_put_bucket_notification_configuration"], "bucket", "configuration")
	assertRequired(t, byName["s3_put_bucket_lifecycle_configuration"], "bucket", "configuration")
	assertRequired(t, byName["s3_presign_get_object"], "bucket", "key")
	assertRequired(t, byName["s3_put_bucket_versioning"], "bucket", "status")
	if len(byName["s3_list_buckets"].InputSchema.Properties) != 0 {
		t.Error("s3_list_buckets expected no input properties")
	}
}

func assertRequired(t *testing.T, tool mcplib.Tool, want ...string) {
	t.Helper()
	required := make(map[string]bool, len(tool.InputSchema.Required))
	for _, r := range tool.InputSchema.Required {
		required[r] = true
	}
	for _, w := range want {
		if !required[w] {
			t.Errorf("tool %s required = %v, want %q", tool.Name, tool.InputSchema.Required, w)
		}
		if !hasProperty(tool, w) {
			t.Errorf("tool %s missing schema property %q", tool.Name, w)
		}
	}
}

func hasProperty(tool mcplib.Tool, name string) bool {
	_, ok := tool.InputSchema.Properties[name]
	return ok
}

func TestRegisterS3Tools_DuplicateError(t *testing.T) {
	srv, _ := newTestServer(t, false)
	err := RegisterS3Tools(srv)
	if err == nil {
		t.Fatal("second RegisterS3Tools expected duplicate error")
	}
	if !strings.Contains(err.Error(), "duplicate MCP tool") {
		t.Errorf("error = %q, want duplicate MCP tool", err.Error())
	}
}

type fakeAPIError struct {
	code    string
	message string
}

func (e fakeAPIError) Error() string        { return e.code + ": " + e.message }
func (e fakeAPIError) ErrorCode() string    { return e.code }
func (e fakeAPIError) ErrorMessage() string { return e.message }

func TestServer_Invoke(t *testing.T) {
	t.Run("success returns structured JSON", func(t *testing.T) {
		srv, s3port := newTestServer(t, false)
		s3port.EXPECT().ListBuckets(mock.Anything).Return(&s3.ListBucketsOutput{
			Buckets: []s3types.Bucket{{Name: aws.String("one")}},
		}, nil)
		res := srv.Invoke(context.Background(), "s3_list_buckets", map[string]any{})
		if res.IsError {
			t.Fatalf("unexpected tool error: %s", resultText(res))
		}
		if res.StructuredContent == nil {
			t.Error("StructuredContent is nil")
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(resultText(res)), &payload); err != nil {
			t.Fatalf("unmarshal text content: %v", err)
		}
		buckets, ok := payload["buckets"].([]any)
		if !ok || len(buckets) != 1 {
			t.Errorf("buckets = %v", payload["buckets"])
		}
		if buckets[0].(map[string]any)["name"] != "one" {
			t.Errorf("bucket name = %v", buckets[0])
		}
	})

	t.Run("validation error maps to tool error", func(t *testing.T) {
		srv, _ := newTestServer(t, false)
		res := srv.Invoke(context.Background(), "s3_create_bucket", map[string]any{})
		if !res.IsError {
			t.Fatal("expected tool error")
		}
		if got := resultText(res); got != `tool "s3_create_bucket": invalid arguments: bucket is required` {
			t.Errorf("error text = %q", got)
		}
	})

	t.Run("upstream error maps to tool error", func(t *testing.T) {
		srv, s3port := newTestServer(t, false)
		s3port.EXPECT().ListBuckets(mock.Anything).Return(nil, fakeAPIError{code: "NoSuchBucket", message: "missing"})
		res := srv.Invoke(context.Background(), "s3_list_buckets", nil)
		if !res.IsError {
			t.Fatal("expected tool error")
		}
		if got := resultText(res); got != `tool "s3_list_buckets": NoSuchBucket: missing` {
			t.Errorf("error text = %q", got)
		}
	})

	t.Run("unknown tool maps to tool error", func(t *testing.T) {
		srv, _ := newTestServer(t, false)
		res := srv.Invoke(context.Background(), "s3_unknown", map[string]any{})
		if !res.IsError || !strings.Contains(resultText(res), "not registered") {
			t.Errorf("result = %+v text=%q", res, resultText(res))
		}
	})
}

func TestServer_InvokeReadOnly(t *testing.T) {
	srv, s3port := newTestServer(t, true)

	res := srv.Invoke(context.Background(), "s3_create_bucket", map[string]any{"bucket": "blocked"})
	if !res.IsError {
		t.Fatal("expected read-only tool error")
	}
	want := `tool "s3_create_bucket": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
	if got := resultText(res); got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}

	s3port.EXPECT().ListBuckets(mock.Anything).Return(&s3.ListBucketsOutput{}, nil)
	res = srv.Invoke(context.Background(), "s3_list_buckets", map[string]any{})
	if res.IsError {
		t.Fatalf("read tool blocked in read-only mode: %s", resultText(res))
	}
}

func TestServer_StartBindError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()
	srv, _ := newTestServer(t, false)
	err = srv.Start(ln.Addr().String())
	if err == nil {
		t.Fatal("Start on occupied port expected error")
	}
	if !strings.Contains(err.Error(), "mcp server: listen on "+ln.Addr().String()) {
		t.Errorf("error = %q, want address and mcp server listen prefix", err.Error())
	}
}

func TestServer_StreamableHTTP_Integration(t *testing.T) {
	srv, s3port := newTestServer(t, false)
	s3port.EXPECT().ListBuckets(mock.Anything).Return(&s3.ListBucketsOutput{
		Buckets: []s3types.Bucket{{Name: aws.String("integration-bucket")}},
	}, nil).Maybe()
	s3port.EXPECT().HeadBucket(mock.Anything, mock.MatchedBy(func(in *s3.HeadBucketInput) bool {
		return aws.ToString(in.Bucket) == "integration-bucket"
	})).Return(&s3.HeadBucketOutput{}, nil).Maybe()

	startErr := make(chan error, 1)
	go func() { startErr <- srv.Start("127.0.0.1:0") }()

	deadline := time.Now().Add(3 * time.Second)
	for srv.Addr() == "" {
		if time.Now().After(deadline) {
			t.Fatal("MCP server did not bind in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !strings.HasSuffix(srv.Endpoint(), "/mcp") {
		t.Errorf("Endpoint() = %q, want /mcp suffix", srv.Endpoint())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tr, err := transport.NewStreamableHTTP(srv.Endpoint())
	if err != nil {
		t.Fatalf("NewStreamableHTTP: %v", err)
	}
	c := client.NewClient(tr)
	if err := c.Start(ctx); err != nil {
		t.Fatalf("client.Start: %v", err)
	}
	defer func() { _ = c.Close() }()

	initReq := mcplib.InitializeRequest{}
	initReq.Params.ClientInfo = mcplib.Implementation{Name: "test-client", Version: "1.0.0"}
	initRes, err := c.Initialize(ctx, initReq)
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	if initRes.ServerInfo.Name != serverName {
		t.Errorf("server name = %q, want %q", initRes.ServerInfo.Name, serverName)
	}

	listRes, err := c.ListTools(ctx, mcplib.ListToolsRequest{})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(listRes.Tools) != 27 {
		t.Fatalf("tools/list returned %d tools, want 27", len(listRes.Tools))
	}
	found := false
	for _, tool := range listRes.Tools {
		if tool.Name == "s3_list_buckets" {
			found = true
			if tool.Annotations.ReadOnlyHint == nil || !*tool.Annotations.ReadOnlyHint {
				t.Error("s3_list_buckets ReadOnlyHint should be true in tools/list")
			}
		}
	}
	if !found {
		t.Error("tools/list missing s3_list_buckets")
	}

	callReq := mcplib.CallToolRequest{}
	callReq.Params.Name = "s3_list_buckets"
	callReq.Params.Arguments = map[string]any{}
	callRes, err := c.CallTool(ctx, callReq)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if callRes.IsError {
		t.Fatalf("CallTool s3_list_buckets error: %s", resultText(callRes))
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(resultText(callRes)), &payload); err != nil {
		t.Fatalf("unmarshal call result: %v", err)
	}
	buckets := payload["buckets"].([]any)
	if len(buckets) != 1 || buckets[0].(map[string]any)["name"] != "integration-bucket" {
		t.Errorf("buckets = %v", payload["buckets"])
	}

	headReq := mcplib.CallToolRequest{}
	headReq.Params.Name = "s3_head_bucket"
	headReq.Params.Arguments = map[string]any{"bucket": "integration-bucket"}
	headRes, err := c.CallTool(ctx, headReq)
	if err != nil {
		t.Fatalf("CallTool s3_head_bucket: %v", err)
	}
	if headRes.IsError {
		t.Fatalf("CallTool s3_head_bucket error: %s", resultText(headRes))
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	select {
	case err := <-startErr:
		if err != nil {
			t.Errorf("Start returned error after shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Error("Start did not return after Shutdown")
	}
}

func TestServer_StreamableHTTP_Integration_ReadOnlyError(t *testing.T) {
	srv, _ := newTestServer(t, true)
	startErr := make(chan error, 1)
	go func() { startErr <- srv.Start("127.0.0.1:0") }()
	deadline := time.Now().Add(3 * time.Second)
	for srv.Addr() == "" {
		if time.Now().After(deadline) {
			t.Fatal("MCP server did not bind in time")
		}
		time.Sleep(5 * time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tr, err := transport.NewStreamableHTTP(srv.Endpoint())
	if err != nil {
		t.Fatalf("NewStreamableHTTP: %v", err)
	}
	c := client.NewClient(tr)
	if err := c.Start(ctx); err != nil {
		t.Fatalf("client.Start: %v", err)
	}
	defer func() { _ = c.Close() }()
	initReq := mcplib.InitializeRequest{}
	initReq.Params.ClientInfo = mcplib.Implementation{Name: "ro-client", Version: "1.0.0"}
	if _, err := c.Initialize(ctx, initReq); err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	callReq := mcplib.CallToolRequest{}
	callReq.Params.Name = "s3_create_bucket"
	callReq.Params.Arguments = map[string]any{"bucket": "nope"}
	res, err := c.CallTool(ctx, callReq)
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError true in read-only mode")
	}
	want := `tool "s3_create_bucket": blocked: server is in read-only mode (READ_ONLY_MODE=true)`
	if got := resultText(res); got != want {
		t.Errorf("error text = %q, want %q", got, want)
	}
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	select {
	case err := <-startErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("Start returned error after shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Error("Start did not return after Shutdown")
	}
}

func resultText(res *mcplib.CallToolResult) string {
	if res == nil {
		return ""
	}
	for _, c := range res.Content {
		switch v := c.(type) {
		case mcplib.TextContent:
			return v.Text
		case *mcplib.TextContent:
			return v.Text
		}
	}
	return ""
}
