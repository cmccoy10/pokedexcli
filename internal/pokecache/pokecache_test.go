package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
		val, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected to find key %s", c.key)
			continue
		}
		if !bytes.Equal(val, c.val) {
			t.Errorf("expected value %s, got %s", string(c.val), string(val))
		}
	}
}

func TestGetMissingKey(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	val, ok := cache.Get("https://does-not-exist.com")
	if ok {
		t.Errorf("expected ok to be false for missing key")
	}
	if val != nil {
		t.Errorf("expected nil value for missing key, got %v", val)
	}
}

func TestOverwriteKey(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)
	key := "https://example.com"

	cache.Add(key, []byte("initial"))
	cache.Add(key, []byte("updated"))

	val, ok := cache.Get(key)
	if !ok {
		t.Errorf("expected to find key %s", key)
	}
	if !bytes.Equal(val, []byte("updated")) {
		t.Errorf("expected updated value, got %s", string(val))
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
