package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type TokenBucket struct {

	// max amount of tokens
	BucketCapacity float64

	// current amount of tokens in bucket
	CurrTokenCount float64

	// tokens per second
	// add a token to the capacity
	RefillRate float64

	// track last time bucket was reset
	// reset bucket when LastRefill == given const for refill
	LastRefill time.Time

	Mu sync.Mutex
}

// acc tokens since LastRefill
// add to CurrTokenCount up to BucketCapacity
// called internally by Consume before checking token count
func (tb *TokenBucket) refill() {
	now := time.Now()
	elapsed := now.Sub(tb.LastRefill).Seconds()
	tokensToAdd := elapsed * tb.RefillRate
	tb.CurrTokenCount = min(tb.BucketCapacity, tb.CurrTokenCount+tokensToAdd)
	tb.LastRefill = now
}

// refil bucket
// try to take one token
// return true if request is allowed, else false
func (tb *TokenBucket) Consume() bool {
	tb.Mu.Lock()
	defer tb.Mu.Unlock()
	tb.refill()
	if tb.CurrTokenCount >= 1 {
		tb.CurrTokenCount--
		return true
	}
	return false
}

// per-client buckets keyed by IP address
var buckets = make(map[string]*TokenBucket)
var bucketsMu sync.Mutex

// returns the existing bucket for an IP or creates a new one
func getBucket(ip string) *TokenBucket {
	bucketsMu.Lock()
	defer bucketsMu.Unlock()
	if _, exists := buckets[ip]; !exists {
		buckets[ip] = &TokenBucket{
			BucketCapacity: 4,
			// start full
			CurrTokenCount: 4,
			// 1 token per second
			RefillRate: 1,
			LastRefill: time.Now(),
		}
	}
	return buckets[ip]
}

// gin middleware
// look up client bucket by IP
// rejects with 429 if empty
func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		bucket := getBucket(ip)
		if !bucket.Consume() {
			c.IndentedJSON(http.StatusTooManyRequests, gin.H{
				"message": "rate limit exceeded, try again later",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}