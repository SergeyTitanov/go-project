package storage

import (
	"strconv"
	"sync"
)

type Memory struct {
	mu    sync.RWMutex
	links map[string]string
	users map[string][]string
}

func New() *Memory {
	return &Memory{links: make(map[string]string), users: make(map[string][]string)}
}

func (m *Memory) Add(user, original string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := strconv.FormatInt(int64(len(m.links))+1, 36)
	m.links[id] = original
	m.users[user] = append(m.users[user], id)
	return id
}

func (m *Memory) Get(id string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.links[id]
	return url, ok
}

type Link struct {
	ID       string
	Original string
}

func (m *Memory) List(user string) []Link {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var links []Link
	for _, id := range m.users[user] {
		links = append(links, Link{id, m.links[id]})
	}
	return links
}
