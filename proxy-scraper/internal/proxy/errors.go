package proxy

import "errors"

var (
	ErrNoAvailableProxy = errors.New("no available proxies")
	ErrProxyNotFound    = errors.New("proxy not found")
	ErrEmptyProxyList   = errors.New("empty proxy list")
)
