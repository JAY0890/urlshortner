package storage

import "sync"

type Urls struct {
	mu     sync.RWMutex
	urls   map[string]string
	clicks map[string]int64
}

func NewUrls() *Urls {
	return &Urls{
		urls:   make(map[string]string),
		clicks: make(map[string]int64),
	}
}

// Add stores a short code → URL mapping.
func (u *Urls) Add(key, val string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.urls[key] = val
	u.clicks[key] = 0
}

// Exists checks if a short code is registered.
func (u *Urls) Exists(key string) bool {
	u.mu.RLock()
	defer u.mu.RUnlock()
	_, ok := u.urls[key]
	return ok
}

// Get returns the original URL for a short code and increments the click counter.
func (u *Urls) Get(key string) (string, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	val, ok := u.urls[key]
	if ok {
		u.clicks[key]++
	}
	return val, ok
}

// ValueExist checks if a URL has already been shortened and returns its code.
func (u *Urls) ValueExist(value string) (string, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	for k, v := range u.urls {
		if value == v {
			return k, true
		}
	}
	return "", false
}

// Delete removes a short code mapping.
func (u *Urls) Delete(key string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if _, ok := u.urls[key]; !ok {
		return false
	}
	delete(u.urls, key)
	delete(u.clicks, key)
	return true
}

// Stats returns the original URL and click count for a short code.
func (u *Urls) Stats(key string) (url string, clickCount int64, exists bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	url, exists = u.urls[key]
	if exists {
		clickCount = u.clicks[key]
	}
	return
}