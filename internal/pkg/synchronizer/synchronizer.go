package synchronizer

import "sync"

type SyncKey string

type function struct {
	key      SyncKey
	executer func()
}

type Sync struct {
	syncChan chan function
	fnPool   map[SyncKey]syncValue

	fnPoolMutex *sync.Mutex
}

type syncValue struct {
	dropCh    chan any
	dropCount int
}

func (s *Sync) RunSync(key SyncKey, fn func()) {

	s.fnPoolMutex.Lock()

	s.syncChan <- function{
		key:      key,
		executer: fn,
	}

	ch := make(chan any)

	s.fnPool[key] = syncValue{
		dropCh:    ch,
		dropCount: 1,
	}

	s.fnPoolMutex.Unlock()

	<-ch

}

func (s *Sync) RunSyncORWait(key SyncKey, fn func()) {
	s.fnPoolMutex.Lock()

	if syncValue, ok := s.fnPool[key]; ok {
		syncValue.dropCount++
		s.fnPool[key] = syncValue

		s.fnPoolMutex.Unlock()

		<-syncValue.dropCh
	} else {

	}

}

func (s *Sync) dropFn(fnKey SyncKey) {
	s.fnPoolMutex.Lock()
	defer s.fnPoolMutex.Unlock()

	for range s.fnPool[fnKey].dropCount {
		s.fnPool[fnKey].dropCh <- nil
	}

	delete(s.fnPool, fnKey)

}

func (s *Sync) process() {
	for fn := range s.syncChan {
		fn.executer()
		s.dropFn(fn.key)
	}
}
