package model

import "time"

type PacketInfo struct {
	Timestamp time.Time
	SrcIP     string
	DstIP     string
	SrcPort   int
	DstPort   int
	Length    int
	Protocol  string
}

type ProcessInfo struct {
	PID  int32
	Name string
}

type ProcessTraffic struct {
	PID          int32
	Name         string
	UploadBytes  uint64
	DowloadBytes uint64
	UploadSpeed  float64
	DowloadSpeed float64
}

type TrafficReport struct {
	TotalUploadSpeed  float64
	TotalDownloadSeed float64
	TopProcesses      []ProcessTraffic
}
