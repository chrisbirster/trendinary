// Package httpbudget bounds discovery response bodies and transport pools.
package httpbudget

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"time"
)

const (
	MaxJSONBytes = 2 << 20
	MaxFeedBytes = 1 << 20
)

var ErrResponseTooLarge = errors.New("discovery response exceeds byte budget")
var ErrInvalidReadLimit = errors.New("invalid discovery response byte limit")

func transport() *http.Transport {
	return &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		DialContext:       (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2: true,
		MaxIdleConns:      8, MaxIdleConnsPerHost: 2, MaxConnsPerHost: 4,
		IdleConnTimeout: 30 * time.Second, TLSHandshakeTimeout: 5 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second, ExpectContinueTimeout: time.Second,
		MaxResponseHeaderBytes: 64 << 10,
		ReadBufferSize:         4096, WriteBufferSize: 4096,
	}
}

var discoveryTransport = transport()
var streamTransport = transport()

// NewClient preserves each adapter's deadline while sharing a bounded pool.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: discoveryTransport, Timeout: timeout}
}

// NewStreamClient intentionally has no overall timeout: Jetstream's websocket
// is long-lived. Its collector already owns cancellation and idle detection.
func NewStreamClient() *http.Client {
	return &http.Client{Transport: streamTransport}
}

// ReadAll rejects an oversized response instead of silently accepting a prefix.
// HTTP's automatic gzip decoding occurs before this limit is applied.
func ReadAll(r io.Reader, limit int64) ([]byte, error) {
	if limit < 0 || limit == math.MaxInt64 {
		return nil, ErrInvalidReadLimit
	}
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrResponseTooLarge
	}
	return data, nil
}

func DecodeJSON(r io.Reader, target any) error {
	data, err := ReadAll(r, MaxJSONBytes)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
