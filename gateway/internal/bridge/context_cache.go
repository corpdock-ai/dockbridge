package bridge

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type cachedEntry struct {
	Sender    string
	Text      string
	Images    []string
	CreatedAt time.Time
}

// RoomContextCache maintains a bounded short-term memory window (default 5 minutes) per group
// so images sent just before an @mention question are automatically merged into the multimodal prompt.
type RoomContextCache struct {
	mu           sync.Mutex
	ttl          time.Duration
	maxTexts     int
	maxImages    int
	maxRooms     int
	rooms        map[string][]cachedEntry
}

func NewRoomContextCache(ttl time.Duration, maxTexts, maxImages int) *RoomContextCache {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	if maxTexts <= 0 {
		maxTexts = 12
	}
	if maxImages <= 0 {
		maxImages = 3
	}
	return &RoomContextCache{
		ttl:       ttl,
		maxTexts:  maxTexts,
		maxImages: maxImages,
		maxRooms:  256,
		rooms:     make(map[string][]cachedEntry),
	}
}

func roomKey(robotID, roomName string) string {
	return strings.TrimSpace(robotID) + "|" + strings.TrimSpace(roomName)
}

// Record stores an inbound message or image into the room's rolling window.
func (c *RoomContextCache) Record(robotID, roomName, sender, text string, images []string) {
	key := roomKey(robotID, roomName)
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.rooms) >= c.maxRooms {
		for k, list := range c.rooms {
			if len(list) == 0 || now.Sub(list[len(list)-1].CreatedAt) > c.ttl {
				delete(c.rooms, k)
			}
		}
	}

	existing := c.pruneExpiredLocked(c.rooms[key], now)
	cpImgs := make([]string, 0, len(images))
	for _, img := range images {
		if s := strings.TrimSpace(img); s != "" {
			cpImgs = append(cpImgs, s)
		}
	}
	existing = append(existing, cachedEntry{
		Sender:    strings.TrimSpace(sender),
		Text:      strings.TrimSpace(text),
		Images:    cpImgs,
		CreatedAt: now,
	})
	if len(existing) > c.maxTexts*2 {
		existing = existing[len(existing)-c.maxTexts*2:]
	}
	c.rooms[key] = existing
}

// Snapshot returns recent text context lines and recent Base64 images within TTL (excluding duplicate images).
func (c *RoomContextCache) Snapshot(robotID, roomName string) (texts []string, images []string) {
	key := roomKey(robotID, roomName)
	now := time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()

	valid := c.pruneExpiredLocked(c.rooms[key], now)
	c.rooms[key] = valid

	seenImg := make(map[string]struct{})
	for _, e := range valid {
		if e.Text != "" {
			if e.Sender != "" {
				texts = append(texts, fmt.Sprintf("%s: %s", e.Sender, e.Text))
			} else {
				texts = append(texts, e.Text)
			}
		}
		for _, img := range e.Images {
			if _, dup := seenImg[img]; !dup {
				seenImg[img] = struct{}{}
				images = append(images, img)
			}
		}
	}
	if len(texts) > c.maxTexts {
		texts = texts[len(texts)-c.maxTexts:]
	}
	if len(images) > c.maxImages {
		images = images[len(images)-c.maxImages:]
	}
	return texts, images
}

func (c *RoomContextCache) pruneExpiredLocked(list []cachedEntry, now time.Time) []cachedEntry {
	if len(list) == 0 {
		return nil
	}
	out := make([]cachedEntry, 0, len(list))
	for _, item := range list {
		if now.Sub(item.CreatedAt) <= c.ttl {
			out = append(out, item)
		}
	}
	return out
}
