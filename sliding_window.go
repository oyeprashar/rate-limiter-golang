package main

import (
	"time"
)

/*

	Now sliding window checks the last x mins of requests so we need to
	maintain a queue with the requests from which we remove and append
	requests and that answers our IsAllowedRquest


*/

type SlidingWindowRateLimiterClientConfig struct {
	requestQueue        *[]time.Time
	windowSizeInSeconds time.Duration // check if this needs to be duration
	requestLimit        int
}

func NewSlidingWindowRateLimiterClientConfig(windowSizeInSeconds time.Duration, requestLimit int) *SlidingWindowRateLimiterClientConfig {
	return &SlidingWindowRateLimiterClientConfig{
		requestQueue:        &[]time.Time{},
		windowSizeInSeconds: windowSizeInSeconds,
		requestLimit:        requestLimit,
	}
}

type SlidingWindowRateLimiter struct {
	clientConfigMap map[string]*SlidingWindowRateLimiterClientConfig
}

func (sw *SlidingWindowRateLimiter) AddConfig(clientId string, config *SlidingWindowRateLimiterClientConfig) {
	sw.clientConfigMap[clientId] = config

}

func (sw *SlidingWindowRateLimiter) evictOldRequest(clientConfig *SlidingWindowRateLimiterClientConfig, timeStamp time.Time) {

	/*
		- Since the timestamps are all ordered, we just need to find the first expired request and then slice from there
		- Since the queue is ordered by the timestamps, we iterate from the end of the array and find the first expired
			elements from here till the start of the queue are all expired as well


	*/

	for i := len(*clientConfig.requestQueue) - 1; i >= 0; i-- {
		if timeStamp.Sub((*clientConfig.requestQueue)[i]) >= clientConfig.windowSizeInSeconds {
			*clientConfig.requestQueue = (*clientConfig.requestQueue)[i+1:]
			return
		}
	}

}

func (sw *SlidingWindowRateLimiter) IsRequestAllowed(clientId string, timeStamp time.Time) bool {
	clientConfig := sw.clientConfigMap[clientId]
	sw.evictOldRequest(clientConfig, timeStamp)

	if len(*clientConfig.requestQueue) < clientConfig.requestLimit {
		*clientConfig.requestQueue = append(*clientConfig.requestQueue, timeStamp)
		return true
	}

	return false

}
