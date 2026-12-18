package main

/*
	So fixed window algo is about a start timestamp
	Since the window start is fixed to this time stamp, we reset when time is
	up and no decrement is needed hence we do not maintain the actual requests
*/

import (
	"time"
)

type FixedWindowRateLimiterClientConfig struct {
	requestLimit        int
	windowSizeInSeconds float64
	requestServed       int
	windowStart         time.Time
}

type FixedWindowRateLimiter struct {
	clientConfig map[string]*FixedWindowRateLimiterClientConfig
}

func NewClientConfig(limit int, windowSizeInSeconds float64) *FixedWindowRateLimiterClientConfig {

	return &FixedWindowRateLimiterClientConfig{
		requestLimit:        limit,
		requestServed:       0,
		windowSizeInSeconds: windowSizeInSeconds,
		windowStart:         time.Now(),
	}
}

func NewFixedWindowRateLimiter() *FixedWindowRateLimiter {
	clientConfigMap := make(map[string]*FixedWindowRateLimiterClientConfig)
	return &FixedWindowRateLimiter{
		clientConfig: clientConfigMap,
	}
}

func (fw *FixedWindowRateLimiter) AddClientConfig(clientId string, clientConfig *FixedWindowRateLimiterClientConfig) {
	fw.clientConfig[clientId] = clientConfig
}

func (fw *FixedWindowRateLimiter) reset(clientId string, timeStamp time.Time) {

	clientConfig := fw.clientConfig[clientId]

	if timeStamp.Sub(clientConfig.windowStart).Seconds() >= clientConfig.windowSizeInSeconds {
		clientConfig.requestServed = 0
		clientConfig.windowStart = timeStamp
	}

}

func (fw *FixedWindowRateLimiter) IsRequestAllowed(clientId string, timeStamp time.Time) bool {

	fw.reset(clientId, timeStamp)

	clientConfig := fw.clientConfig[clientId]

	if clientConfig.requestServed < clientConfig.requestLimit {
		clientConfig.requestServed++
		return true
	}

	return false

}
