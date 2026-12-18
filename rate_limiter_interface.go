package main

import "time"

type RateLimiter interface {
	IsRequestAllowed(clientId string, timeStamp time.Time) bool
}
