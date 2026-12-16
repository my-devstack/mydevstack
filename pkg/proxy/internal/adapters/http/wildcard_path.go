package httphandlers

import (
	"net/http"
	"net/url"
	"strings"
)

// wildcardPathPrefixes are the generated routes whose final parameter is a
// chi wildcard ("{name:*}"). chi v5 wildcard nodes match a single URL segment,
// so raw slash values must be escaped before routing; the existing handlers
// decode them again through urlParam (url.QueryUnescape).
var wildcardPathPrefixes = []string{
	// Most specific first: the remainder after the prefix is the wildcard
	// value, so static route sub-paths must stay outside the escaped segment.
	"/ecr/images/details/",
	"/ecr/images/batch-get/",
	"/ecr/images/batch-delete/",
	"/ecr/images/",
	"/ecr/repositories/",
	"/ecr/tags/",
	"/ecs/tasks/",
	"/ssm/parameters-by-path/",
}

// encodeWildcardPathSegments preserves "/" inside wildcard path parameters for
// the generated chi routes without changing route patterns or URLParam names.
// RawPath is rebuilt from the decoded URL.Path so a pre-existing escape (for
// example "%20") cannot leave raw slashes in the value chi routes on.
func encodeWildcardPathSegments(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if encoded, ok := encodeWildcardPath(r.URL.Path); ok {
			r.URL.RawPath = encoded
		}
		next.ServeHTTP(w, r)
	})
}

func encodeWildcardPath(path string) (string, bool) {
	for _, prefix := range wildcardPathPrefixes {
		if !strings.HasPrefix(path, prefix) {
			continue
		}
		rest := strings.TrimPrefix(path, prefix)
		if rest == "" || !strings.Contains(rest, "/") {
			return "", false
		}
		return prefix + url.PathEscape(rest), true
	}
	return "", false
}
