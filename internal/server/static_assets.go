package server

import (
	"io/fs"
	"strings"
)

const (
	// immutableCacheControl is safe only for a URL whose bytes never change:
	// Vite emits content-hashed filenames under /_app/.
	immutableCacheControl = "public, max-age=31536000, immutable"
	// noStoreCacheControl keeps a failure out of the browser cache.
	noStoreCacheControl = "no-store"
)

// HashedAssetCacheControl picks the Cache-Control value for a request under the
// hashed asset root.
//
// A missing chunk is normal: after a redeploy an already-open tab keeps asking
// for the previous build's filenames. Marking that 404 immutable would let the
// browser replay it for a year, so no retry or reload could ever recover the
// tab. Only a file this build actually ships is immutable, and fs.ValidPath
// keeps the lookup inside the embedded build.
func HashedAssetCacheControl(distFS fs.FS, urlPath string) string {
	relative := strings.TrimPrefix(urlPath, "/")
	if !fs.ValidPath(relative) {
		return noStoreCacheControl
	}
	if _, err := fs.Stat(distFS, relative); err != nil {
		return noStoreCacheControl
	}
	return immutableCacheControl
}
