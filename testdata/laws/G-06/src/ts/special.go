package ts

import (
	"os"
	"sync"
)

type customLock struct{}

func (*customLock) Lock()   {}
func (*customLock) Unlock() {}

func nonSyncLock(l *customLock, f *os.File) {
	l.Lock()
	defer l.Unlock()
	_, _ = f.Stat()
}

type embedded struct{ sync.Mutex }

func embeddedMutex(e *embedded, f *os.File) {
	e.Lock()
	defer e.Unlock()
	_, _ = f.Stat() // want "lock held across blocking operation os.File.Stat"
}

type myMutex = sync.Mutex

func aliasMutex(m *myMutex, f *os.File) {
	m.Lock()
	defer m.Unlock()
	_ = f.Close() // want "lock held across blocking operation os.File.Close"
}

type customRW struct{}

func (*customRW) RLock()   {}
func (*customRW) RUnlock() {}
func (*customRW) Lock()    {}
func (*customRW) Unlock()  {}

func nonSyncRW(rw *customRW, f *os.File) {
	rw.RLock()
	defer rw.RUnlock()
	_, _ = f.Stat()
}

type Mutex struct{}

func (*Mutex) Lock()   {}
func (*Mutex) Unlock() {}

func localNamedMutex(m *Mutex, f *os.File) {
	m.Lock()
	defer m.Unlock()
	_, _ = f.Stat()
}

type callback struct{ fn func() }

func fieldCallback(c *callback) {
	c.fn()
}
