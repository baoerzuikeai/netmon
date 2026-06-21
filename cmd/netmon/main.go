package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/baoerzuikeai/netmon/internal/capture"
	"github.com/baoerzuikeai/netmon/internal/engine"
	"github.com/baoerzuikeai/netmon/internal/process"
	"github.com/baoerzuikeai/netmon/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	devFlag := flag.String("i", "", "指定要监听的网卡名称 (例如: eth0, wlan0)")

	flag.Parse()

	if *devFlag == "" {
		fmt.Println("请指定网卡参数。例如: sudo ./netmon -i eth0")
		sniffer := capture.NewPcapSniffer()
		devs, _ := sniffer.FindAllDevices()
		fmt.Println("\n本机可用网卡列表:")
		for _, d := range devs {
			fmt.Printf("- %s (IP: %v)\n", d.Name, d.IPs)
		}
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	sniffer := capture.NewPcapSniffer()
	tracker := process.NewTracker(0) // 默认 1 秒刷新进程缓存

	coreEngine := engine.New(sniffer, tracker)

	reportChan, err := coreEngine.Start(ctx, *devFlag)
	if err != nil {
		log.Fatalf("引擎启动失败: %v\n", err)
	}

	m := tui.New(reportChan)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Fatalf("TUI 运行崩溃: %v", err)
	}

	fmt.Println("监控已结束。")
}
