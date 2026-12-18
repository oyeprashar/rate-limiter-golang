package main

import "testing"

/*
	This file is to practice writing unit test cases in case it is needed during the interview
*/

var tokenBucketRateLimit *TokenBucketRateLimit
var tokenBucketRateLimitClientConfig *TokenBucketRateLimitClientConfig

// init runs before anything in this file and hence we avoid initializing same objects over and over
// init only runs when we are testing the UTs and they do not run during the build
func init() {
	tokenBucketRateLimit = NewTokenBucketRateLimit()
	tokenBucketRateLimitClientConfig = NewTokenBucketRateLimitClientConfig(1, 2)
	tokenBucketRateLimit.AddClient("123", tokenBucketRateLimitClientConfig)
}

func TestTokenBucketRateLimitHappyFlow(t *testing.T) {
	now := tokenBucketRateLimitClientConfig.lastRefillTimestamp

	for i, want := range []bool{true, true, false} {
		if got := tokenBucketRateLimit.IsRequestAllowed("123", now); got != want {
			t.Fatalf("request %d: got %t, want %t", i+1, got, want)
		}
	}
}
