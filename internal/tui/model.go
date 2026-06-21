package tui

import (
	"fmt"

	"github.com/baoerzuikeai/netmon/internal/model"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
)

type trafficMsg model.TrafficReport

type Model struct {
	repoChan <-chan model.TrafficReport
	report   model.TrafficReport
	table    table.Model
}

func New(repottChan <-chan model.TrafficReport) Model {
	columns := []table.Column{
		{Title: "PID", Width: 8},
		{Title: "进程名", Width: 20},
		{Title: "上行速度", Width: 15},
		{Title: "下行速度", Width: 15},
		{Title: "累计上行", Width: 15},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithHeight(15),
	)

	return Model{
		repoChan: repottChan,
		table:    t,
	}
}

func waitForTraffic(ch <-chan model.TrafficReport) tea.Cmd {
	return func() tea.Msg {
		report, ok := <-ch
		if !ok {
			return nil
		}
		return trafficMsg(report)
	}
}

func (m Model) Init() tea.Cmd {
	return waitForTraffic(m.repoChan)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case trafficMsg:
		m.report = model.TrafficReport(msg)

		var rows []table.Row
		for _, p := range m.report.TopProcesses {
			rows = append(rows, table.Row{
				fmt.Sprintf("%d", p.PID),
				p.Name,
				formatBytes(p.UploadSpeed) + "/s",
				formatBytes(p.DowloadSpeed) + "/s",
				formatBytes(float64(p.UploadBytes)),
			})
		}
		m.table.SetRows(rows)
		return m, waitForTraffic(m.repoChan)
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func formatBytes(b float64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%.0f B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
func (m Model) View() string {
	header := fmt.Sprintf("⚡ NetMon | 全局上行: %s/s | 全局下行: %s/s\n\n",
		formatBytes(m.report.TotalUploadSpeed),
		formatBytes(m.report.TotalDownloadSeed))

	return header + m.table.View() + "\n\n按 'q' 退出"
}
