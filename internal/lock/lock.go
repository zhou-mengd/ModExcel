package lock

import (
	"fmt"
	"sync"
)

type MemLock struct {
	lm sync.Map
}

type lockEntry struct {
	mu    sync.Mutex
	owner string
}

func NewLock() *MemLock {
	return &MemLock{}
}

func (l *MemLock) TryLock(resource string, owner string) bool {
	val, _ := l.lm.LoadOrStore(resource, &lockEntry{})
	entity := val.(*lockEntry)
	locked := entity.mu.TryLock()
	if locked {
		entity.owner = owner
	}
	return locked
}

// Lock 阻塞式获取锁
func (l *MemLock) Lock(resource string, owner string) {
	val, _ := l.lm.LoadOrStore(resource, &lockEntry{})
	entity := val.(*lockEntry)
	entity.mu.Lock()
	entity.owner = owner
}

// UnLock 不能确定有持有所得协成释放
func (l *MemLock) UnLock(resource string) error {
	val, ok := l.lm.Load(resource)
	if !ok {
		return fmt.Errorf("lock not found: %s", resource)
	}
	entity := val.(*lockEntry)
	entity.mu.Unlock()
	return nil
}

func (l *MemLock) ForceUnLock(resource string) {
	l.lm.Delete(resource)
}
