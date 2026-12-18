package main

import (
	"sync"
	"time"
)

/*

	- Intially, each client is given x amount of tokens
	- These tokens are refilled at some rate per second but cannot over flow the limit
	- A request is allowed if a token is available to be used
*/

type TokenBucketRateLimitClientConfig struct {
	tokenLeft           float64
	refillRate          float64
	maxTokenAllowed     float64
	lastRefillTimestamp time.Time
	lock                sync.Mutex
}

func NewTokenBucketRateLimitClientConfig(refillRate, maxTokenAllowed float64) *TokenBucketRateLimitClientConfig {
	return &TokenBucketRateLimitClientConfig{
		tokenLeft:           maxTokenAllowed,
		refillRate:          refillRate,
		maxTokenAllowed:     maxTokenAllowed,
		lastRefillTimestamp: time.Now(),
		lock:                sync.Mutex{},
	}
}

type TokenBucketRateLimit struct {
	clientMap map[string]*TokenBucketRateLimitClientConfig
}

func NewTokenBucketRateLimit() *TokenBucketRateLimit {
	return &TokenBucketRateLimit{
		clientMap: make(map[string]*TokenBucketRateLimitClientConfig),
	}
}

func (tb *TokenBucketRateLimit) AddClient(clientId string, config *TokenBucketRateLimitClientConfig) {
	tb.clientMap[clientId] = config
}

func (tb *TokenBucketRateLimit) refillByClientId(clientId string, timeStamp time.Time) {

	clientConfig := tb.clientMap[clientId]
	timeElapsedInSeconds := float64(timeStamp.Sub(clientConfig.lastRefillTimestamp).Seconds())

	clientConfig.tokenLeft = min(
		float64(clientConfig.tokenLeft+clientConfig.refillRate*timeElapsedInSeconds),
		clientConfig.maxTokenAllowed,
	)

	clientConfig.lastRefillTimestamp = timeStamp
}

func (tb *TokenBucketRateLimit) IsRequestAllowed(clientId string, timeStamp time.Time) bool {

	clientConfig := tb.clientMap[clientId]

	if clientConfig == nil {
		return false
	}

	clientConfig.lock.Lock()
	defer clientConfig.lock.Unlock()

	tb.refillByClientId(clientId, timeStamp)

	if clientConfig.tokenLeft >= 1 {
		clientConfig.tokenLeft--
		return true
	}

	return false

}
