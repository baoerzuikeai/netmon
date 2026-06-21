package engine

import (
	"context"
	"sort"
	"time"

	"github.com/baoerzuikeai/netmon/internal/capture"
	"github.com/baoerzuikeai/netmon/internal/model"
	"github.com/baoerzuikeai/netmon/internal/process"
)

type Engine struct {
	sniffer capture.Sniffer
	tracker process.Tracker
}

type processState struct {
	PID             int32
	Name            string
	UploadTotal     uint64
	DownloadTotal   uint64
	UploadLastSec   uint64
	DownloadLastSec uint64
}

func New(sniffer capture.Sniffer, tracker process.Tracker) *Engine {
	return &Engine{
		sniffer: sniffer,
		tracker: tracker,
	}
}

func (e *Engine) Start(ctx context.Context, deviceName string) (<-chan model.TrafficReport, error) {
	packetChan, err := e.sniffer.Start(ctx, deviceName)
	if err != nil {
		return nil, err
	}

	e.tracker.Start(ctx)

	reportChan := make(chan model.TrafficReport, 1)

	go e.runEventLoop(ctx, packetChan, reportChan)

	return reportChan, nil

}

func (e *Engine) runEventLoop(ctx context.Context, packetChan <-chan model.PacketInfo, reportChan chan<- model.TrafficReport) {
	stats := make(map[int32]*processState)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			close(reportChan)
			return
		case packet, ok := <-packetChan:
			if !ok {
				return
			}
			e.handlerPacket(packet, stats)
		case <-ticker.C:
			report := e.generateReport(stats)

			select {
			case reportChan <- report:
			default:
			}

			e.resetSpeedCounters(stats)
		}
	}
}

func (e *Engine) handlerPacket(packet model.PacketInfo, stats map[int32]*processState) {
	var targetPort int
	var isUpload bool

	targetPort = packet.SrcPort
	isUpload = true

	procInfo, exists := e.tracker.GetProcessByPort(targetPort)
	if !exists {
		targetPort = packet.DstPort
		isUpload = false
		procInfo, exists = e.tracker.GetProcessByPort(targetPort)
		if !exists {
			procInfo = model.ProcessInfo{PID: 0, Name: "Unknown"}
		}
	}

	state, ok := stats[procInfo.PID]
	if !ok {
		state = &processState{
			PID:  procInfo.PID,
			Name: procInfo.Name,
		}
		stats[procInfo.PID] = state
	} else if state.Name == "unknown" && procInfo.Name != "unknown" {
		state.Name = procInfo.Name
	}

	length := uint64(packet.Length)
	if isUpload {
		state.UploadTotal += length
		state.UploadLastSec += length
	} else {
		state.DownloadTotal += length
		state.DownloadLastSec += length
	}
}

func (e *Engine) generateReport(stats map[int32]*processState) model.TrafficReport {
	var report model.TrafficReport
	report.TopProcesses = make([]model.ProcessTraffic, 0, len(stats))

	for _, state := range stats {
		if state.UploadTotal == 0 && state.DownloadTotal == 0 {
			continue
		}

		uploadSpeed := float64(state.UploadLastSec)
		downloadSpeed := float64(state.DownloadLastSec)

		report.TotalUploadSpeed += uploadSpeed
		report.TotalDownloadSeed += downloadSpeed

		report.TopProcesses = append(report.TopProcesses, model.ProcessTraffic{
			PID:          state.PID,
			Name:         state.Name,
			UploadBytes:  state.UploadTotal,
			DowloadBytes: state.DownloadTotal,
			UploadSpeed:  uploadSpeed,
			DowloadSpeed: downloadSpeed,
		})

		sort.Slice(report.TopProcesses, func(i, j int) bool {
			return report.TopProcesses[i].UploadSpeed > report.TopProcesses[j].UploadSpeed
		})
	}
	return report
}

func (e *Engine) resetSpeedCounters(stats map[int32]*processState) {
	for _, state := range stats {
		state.UploadLastSec = 0
		state.DownloadLastSec = 0
	}
}
