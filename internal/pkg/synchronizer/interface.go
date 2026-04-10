package synchronizer

import "sync"

type Synchronizer interface {
	RunSync(SyncKey, func())
	RunSyncORWait(SyncKey, func())
}

func New(operatorCount int) Synchronizer {
	sync := &Sync{
		syncChan:    make(chan function, operatorCount),
		fnPool:      make(map[SyncKey]syncValue),
		fnPoolMutex: &sync.Mutex{},
	}

	go sync.process()

	return sync
}
