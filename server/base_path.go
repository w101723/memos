package server

import (
	"net/http"
	"net/url"
	"strings"
)

func mountAtBasePath(basePath string, next http.Handler) http.Handler {
	if basePath == "" {
		return next
	}
	decodedPath, err := url.PathUnescape(basePath)
	if err != nil {
		panic(err) // Profile.Validate normalizes the configured path before startup.
	}
	numSegments := strings.Count(basePath, "/")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prefix, tail := splitMountPath(r.URL.EscapedPath(), numSegments)
		if prefix != basePath {
			// A browser may spell the same segment with different percent escapes.
			// Compare within segment boundaries, then give it the canonical URL.
			decodedPrefix, err := url.PathUnescape(prefix)
			if err != nil || decodedPrefix != decodedPath || strings.Count(prefix, "/") != numSegments {
				http.NotFound(w, r)
				return
			}
		}
		if tail == "" || prefix != basePath {
			if tail == "" {
				tail = "/"
			}
			location := basePath + tail
			if r.URL.RawQuery != "" || r.URL.ForceQuery {
				location += "?" + r.URL.RawQuery
			}
			w.Header().Set("Location", location)
			w.WriteHeader(http.StatusPermanentRedirect)
			return
		}

		requestURL := *r.URL
		requestURL.Path = strings.TrimPrefix(requestURL.Path, decodedPath)
		if requestURL.RawPath != "" && tail != requestURL.Path {
			requestURL.RawPath = tail
		} else {
			requestURL.RawPath = ""
		}
		request := r.WithContext(r.Context())
		request.URL = &requestURL
		next.ServeHTTP(w, request)
	})
}

func splitMountPath(escapedPath string, numSegments int) (prefix, tail string) {
	if !strings.HasPrefix(escapedPath, "/") {
		return "", ""
	}
	end := 0
	for range numSegments {
		slash := strings.IndexByte(escapedPath[end+1:], '/')
		if slash == -1 {
			return escapedPath, ""
		}
		end += slash + 1
	}
	return escapedPath[:end], escapedPath[end:]
}
