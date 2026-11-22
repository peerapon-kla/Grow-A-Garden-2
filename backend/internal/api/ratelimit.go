package api

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// rateLimiter จำกัดจำนวนคำขอแบบ token bucket ต่อผู้เล่น/IP
// เขียนเองด้วย standard library เท่านั้น (ไม่เพิ่ม dependency)
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
	rate    float64 // เติมโทเคนกี่หน่วยต่อวินาที
	burst   float64 // เก็บได้สูงสุดกี่หน่วย
	lastGC  time.Time
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

func newRateLimiter(rate, burst float64) *rateLimiter {
	return &rateLimiter{
		buckets: make(map[string]*tokenBucket),
		rate:    rate,
		burst:   burst,
		lastGC:  time.Now(),
	}
}

// allow ตรวจว่าคำขอนี้ผ่านได้หรือไม่ แล้วหักโทเคนหนึ่งหน่วย
func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket, ok := l.buckets[key]
	if !ok {
		bucket = &tokenBucket{tokens: l.burst, last: now}
		l.buckets[key] = bucket
	}
	if elapsed := now.Sub(bucket.last).Seconds(); elapsed > 0 {
		bucket.tokens = minF(l.burst, bucket.tokens+elapsed*l.rate)
		bucket.last = now
	}
	if bucket.tokens < 1 {
		l.sweepLocked(now)
		return false
	}
	bucket.tokens -= 1
	l.sweepLocked(now)
	return true
}

// sweepLocked ล้าง bucket ที่ไม่ได้ใช้เกิน 5 นาที (ต้องถือ lock อยู่)
func (l *rateLimiter) sweepLocked(now time.Time) {
	if now.Sub(l.lastGC) < time.Minute {
		return
	}
	l.lastGC = now
	for key, bucket := range l.buckets {
		if now.Sub(bucket.last) > 5*time.Minute {
			delete(l.buckets, key)
		}
	}
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// withRateLimit จำกัดคำขอต่อ IP และต่อผู้เล่น
// ต้องตรวจ IP ก่อนเสมอ เพราะ middleware withPlayerID ออก player id ใหม่ให้คำขอที่ไม่มีคุกกี้
func (s *Server) withRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if host == "" {
			host = "unknown"
		}
		if !s.limiter.allow("ip:"+host, time.Now()) {
			writeRateLimited(w)
			return
		}
		if id := playerID(r); id != "" && !s.limiter.allow("player:"+id, time.Now()) {
			writeRateLimited(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeRateLimited(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "1")
	writeJSON(w, http.StatusTooManyRequests, map[string]string{
		"error": "ส่งคำขอถี่เกินไป — รอสักครู่แล้วลองใหม่",
	})
}
