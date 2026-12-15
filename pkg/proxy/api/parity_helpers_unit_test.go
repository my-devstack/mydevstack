package api

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestCanonicalizePath(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantPath  string
		wantNames []string
	}{
		{"plain", "/s3/buckets", "/s3/buckets", nil},
		{"named param", "/ecr/images/{repositoryName}", "/ecr/images/{}", []string{"repositoryName"}},
		{"wildcard param", "/ecr/repositories/{repositoryName:*}", "/ecr/repositories/{}", []string{"repositoryName"}},
		{"regex param", "/items/{id:[0-9]+}", "/items/{}", []string{"id"}},
		{"bare wildcard", "/ssm/parameters-by-path/*", "/ssm/parameters-by-path/{}", []string{""}},
		{"trailing slash", "/s3/buckets/", "/s3/buckets", nil},
		{"trailing slash with param", "/s3/buckets/{bucket}/", "/s3/buckets/{}", []string{"bucket"}},
		{"root", "/", "/", nil},
		{"query stripped", "/s3/buckets?foo=bar", "/s3/buckets", nil},
		{"multiple params sorted", "/a/{z}/b/{a}", "/a/{}/b/{}", []string{"a", "z"}},
		{"mixed literal and param", "/foo-{id}", "/foo-{}", []string{"id"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotPath, gotNames := canonicalizePath(tc.raw)
			if gotPath != tc.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tc.wantPath)
			}
			if !reflect.DeepEqual(gotNames, tc.wantNames) {
				t.Errorf("names = %v, want %v", gotNames, tc.wantNames)
			}
		})
	}
}

func TestDiffParityBuckets(t *testing.T) {
	routes := []canonicalRoute{
		{Method: "get", Path: "/both", ParamNames: []string{"id"}, RawPath: "/both/{id}"},
		{Method: "get", Path: "/route-only", RawPath: "/route-only"},
		{Method: "get", Path: "/mismatch", ParamNames: []string{"a"}, RawPath: "/mismatch/{a}"},
	}
	specs := []canonicalRoute{
		{Method: "get", Path: "/both", ParamNames: []string{"id"}, RawPath: "/both/{id}"},
		{Method: "get", Path: "/spec-only", RawPath: "/spec-only"},
		{Method: "get", Path: "/mismatch", ParamNames: []string{"b"}, RawPath: "/mismatch/{b}"},
	}

	mismatches, dups := diffParity(routes, specs)
	if len(dups) != 0 {
		t.Fatalf("unexpected duplicates: %v", dups)
	}
	got := map[string]string{}
	for _, m := range mismatches {
		got[m.Method+" "+m.Path] = m.Side
	}
	want := map[string]string{
		"get /route-only": sideRouteOnly,
		"get /spec-only":  sideSpecOnly,
		"get /mismatch":   sideParamNames,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mismatches = %v, want %v", got, want)
	}
}

func TestDiffParityDetectsDuplicates(t *testing.T) {
	routes := []canonicalRoute{
		{Method: "get", Path: "/dup", RawPath: "/dup"},
		{Method: "get", Path: "/dup", RawPath: "/dup/{x}"},
	}
	_, dups := diffParity(routes, nil)
	if len(dups) != 1 || !strings.Contains(dups[0], "router duplicate") {
		t.Fatalf("dups = %v", dups)
	}
}

func TestValidateAllowlist(t *testing.T) {
	now := func() time.Time { return time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC) }
	mismatches := []parityMismatch{
		{Method: "get", Path: "/a/{}", Side: sideParamNames},
		{Method: "get", Path: "/b", Side: sideRouteOnly},
	}

	t.Run("covered and valid", func(t *testing.T) {
		entries := []parityAllowEntry{
			{Method: "get", Path: "/a/{}", Side: sideParamNames, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
			{Method: "get", Path: "/b", Side: sideRouteOnly, Reason: "r", Issue: "B-03", Expires: "2026-12-15"},
		}
		unallowed, errs := validateAllowlist(entries, mismatches, nil, now)
		if len(errs) != 0 || len(unallowed) != 0 {
			t.Fatalf("errs=%v unallowed=%v", errs, unallowed)
		}
	})

	t.Run("stale entry fails", func(t *testing.T) {
		entries := []parityAllowEntry{
			{Method: "get", Path: "/a/{}", Side: sideParamNames, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
			{Method: "get", Path: "/b", Side: sideRouteOnly, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
			{Method: "get", Path: "/gone", Side: sideRouteOnly, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
		}
		_, errs := validateAllowlist(entries, mismatches, nil, now)
		if len(errs) != 1 || !strings.Contains(errs[0], "stale") {
			t.Fatalf("errs = %v", errs)
		}
	})

	t.Run("expired entry fails", func(t *testing.T) {
		entries := []parityAllowEntry{
			{Method: "get", Path: "/a/{}", Side: sideParamNames, Reason: "r", Issue: "B-03", Expires: "2026-12-14"},
			{Method: "get", Path: "/b", Side: sideRouteOnly, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
		}
		_, errs := validateAllowlist(entries, mismatches, nil, now)
		if len(errs) != 1 || !strings.Contains(errs[0], "expired") {
			t.Fatalf("errs = %v", errs)
		}
	})

	t.Run("unallowlisted mismatch reported", func(t *testing.T) {
		entries := []parityAllowEntry{
			{Method: "get", Path: "/a/{}", Side: sideParamNames, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
		}
		unallowed, errs := validateAllowlist(entries, mismatches, nil, now)
		if len(errs) != 0 {
			t.Fatalf("errs = %v", errs)
		}
		if len(unallowed) != 1 || unallowed[0].Path != "/b" {
			t.Fatalf("unallowed = %v", unallowed)
		}
	})

	t.Run("malformed and duplicate entries fail", func(t *testing.T) {
		entries := []parityAllowEntry{
			{Method: "GET", Path: "/a/{}", Side: sideParamNames, Reason: "r", Issue: "B-03", Expires: "2027-06-30"},
			{Method: "get", Path: "/a/{id}", Side: sideParamNames, Reason: "r", Issue: "B-03", Expires: "bogus"},
			{Method: "get", Path: "/b", Side: "made-up", Reason: "", Issue: "B-03", Expires: "2027-06-30"},
		}
		_, errs := validateAllowlist(entries, mismatches, nil, now)
		if len(errs) < 1 {
			t.Fatalf("expected validation errors, got %v", errs)
		}
	})
}
