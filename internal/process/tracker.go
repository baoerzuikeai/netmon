package process

import (
	"context"
	"sync"
	"time"

	"github.com/baoerzuikeai/netmon/internal/model"
	"github.com/shirou/gopsutil/net"
	"github.com/shirou/gopsutil/process"
)

type Tracker interface {
	Start(ctx context.Context)
	GetProcessByPort(port int) (model.ProcessInfo, bool)
}

type portTracker struct {
	mu            sync.RWMutex
	portToProcess map[int]model.ProcessInfo
	pidToName     map[int32]string
	refreshRate   time.Duration
}

func NewTracker(refreshRate time.Duration) Tracker {
	if refreshRate == 0 {
		refreshRate = 1 * time.Second
	}

	return &portTracker{
		portToProcess: make(map[int]model.ProcessInfo),
		pidToName:     make(map[int32]string),
		refreshRate:   refreshRate,
	}
}

func (t *portTracker) Start(ctx context.Context) {
	t.refersh()

	ticker := time.NewTicker(t.refreshRate)
	go func() {
		for {
			select {
			case <-ticker.C:
				t.refersh()
			case <-ctx.Done():
				ticker.Stop()
				return
			}
		}
	}()
}

func (t *portTracker) GetProcessByPort(port int) (model.ProcessInfo, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	info, exists := t.portToProcess[port]

	return info, exists
}

func (t *portTracker) refersh() {
	conns, err := net.Connections("all")
	if err != nil {
		// 后面接日志系统
		return
	}

	newPortMap := make(map[int]model.ProcessInfo)

	for _, conn := range conns {
		if conn.Laddr.Port == 0 || conn.Pid == 0 {
			continue
		}

		port := int(conn.Laddr.Port)
		pid := conn.Pid

		name := t.getProcessName(pid)

		newPortMap[port] = model.ProcessInfo{
			PID:  pid,
			Name: name,
		}
	}

	t.mu.Lock()
	t.portToProcess = newPortMap
	t.mu.Unlock()
}

func (t *portTracker) getProcessName(pid int32) string {
	t.mu.RLock()
	name, exists := t.pidToName[pid]
	t.mu.RUnlock()
	if exists {
		return name
	}

	p, err := process.NewProcess(pid)
	if err != nil {
		return "unknown"
	}

	name, err = p.Name()
	if err != nil {
		return "unknown"
	}

	t.mu.Lock()
	t.pidToName[pid] = name
	t.mu.Unlock()

	return name
}
