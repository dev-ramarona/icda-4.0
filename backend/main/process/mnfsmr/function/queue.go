package fncMnfsmr

// ============================================================
// Antrean rebuild summary di belakang (dipakai perubahan manual: Charter,
// upload perbaikan error). Satu pekerja, scope yang sama digabung, supaya
// simpan banyak baris tidak menahan respons atau rebuild dobel.
// ============================================================

import (
	"fmt"
	"log"
	"sync"
)

var (
	queueOnce    sync.Once
	queueMu      sync.Mutex
	queuePending = map[string]Scope{}
	queueWake    = make(chan struct{}, 1)
)

// QueueRebuild menjadwalkan rebuild summary satu scope (tidak menunggu)
func QueueRebuild(s Scope, updtby string) {
	if s.Datefl == 0 {
		return
	}
	queueOnce.Do(func() { go queueWorker(updtby) })
	queueMu.Lock()
	queuePending[fmt.Sprintf("%d|%v|%s|%s", s.Datefl, s.Airlfl, s.Flnbfl, s.Depart)] = s
	queueMu.Unlock()
	select {
	case queueWake <- struct{}{}:
	default:
	}
}

func queueWorker(updtby string) {
	for range queueWake {
		for {
			queueMu.Lock()
			var s Scope
			found := false
			for k, v := range queuePending {
				s, found = v, true
				delete(queuePending, k)
				break
			}
			queueMu.Unlock()
			if !found {
				break
			}
			if _, err := AfterProcess(s, updtby); err != nil {
				log.Printf("mnfsmr: rebuild antrean %+v gagal: %v", s, err)
			}
		}
	}
}
