package main

import (
	"crypto/tls"
	"net/http"
	"time"
)

var httpReliableTransport = &http.Transport{
	IdleConnTimeout:       180 * time.Second,
	TLSHandshakeTimeout:   30 * time.Second,
	ExpectContinueTimeout: 10 * time.Second,
	ResponseHeaderTimeout: 90 * time.Second,
	MaxIdleConns:          100,
	MaxIdleConnsPerHost:   1,
	MaxConnsPerHost:       1,
	DisableKeepAlives:     false,
	TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true,
	},
}

var reliableClient = &http.Client{
	Timeout:   180 * time.Second,
	Transport: httpReliableTransport,
}
