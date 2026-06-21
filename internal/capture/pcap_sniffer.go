package capture

import (
	"context"
	"fmt"
	"time"

	"github.com/baoerzuikeai/netmon/internal/model"
	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

type pcapSniffer struct{}

func NewPcapSniffer() Sniffer {
	return &pcapSniffer{}
}

func (s *pcapSniffer) FindAllDevices() ([]DeviceMeta, error) {
	devices, err := pcap.FindAllDevs()
	if err != nil {
		return nil, fmt.Errorf("获取网卡列表失败：%w", err)
	}
	var metas []DeviceMeta
	for _, device := range devices {
		if len(device.Addresses) == 0 {
			continue
		}
		var ips []string

		for _, addr := range device.Addresses {
			ips = append(ips, addr.IP.String())
		}
		metas = append(metas, DeviceMeta{
			Name:        device.Name,
			Description: device.Description,
			IPs:         ips,
		})
	}
	return metas, nil

}

func (s *pcapSniffer) Start(ctx context.Context, devicename string) (<-chan model.PacketInfo, error) {
	handle, err := pcap.OpenLive(devicename, 1024, false, 1*time.Second)
	if err != nil {
		return nil, fmt.Errorf("打开网卡 %s 失败：%w", devicename, err)
	}

	if err := handle.SetBPFFilter("tcp or udp"); err != nil {
		handle.Close()
		return nil, fmt.Errorf("设置BPF过滤失败: %w", err)
	}
	packetChan := make(chan model.PacketInfo, 2048)
	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())

	go func() {
		defer handle.Close()
		defer close(packetChan)

		in := packetSource.Packets()

		for {
			select {
			case <-ctx.Done():
				return
			case packet, ok := <-in:
				if !ok {
					return
				}
				info := s.parsePacket(packet)
				if info != nil {
					packetChan <- *info
				}
			}
		}
	}()

	return packetChan, nil
}

func (s *pcapSniffer) parsePacket(packet gopacket.Packet) *model.PacketInfo {
	var info model.PacketInfo
	info.Timestamp = packet.Metadata().Timestamp
	info.Length = packet.Metadata().Length

	if netLayer := packet.NetworkLayer(); netLayer != nil {
		info.SrcIP = netLayer.NetworkFlow().Src().String()
		info.DstIP = netLayer.NetworkFlow().Dst().String()
	} else {
		return nil
	}
	if tcpLayer := packet.Layer(layers.LayerTypeTCP); tcpLayer != nil {
		tcp, _ := tcpLayer.(*layers.TCP)
		info.SrcPort = int(tcp.SrcPort)
		info.DstPort = int(tcp.DstPort)
		info.Protocol = "TCP"
	} else if udpLayer := packet.Layer(layers.LayerTypeUDP); udpLayer != nil {
		udp, _ := udpLayer.(*layers.UDP)
		info.SrcPort = int(udp.SrcPort)
		info.DstPort = int(udp.DstPort)
		info.Protocol = "UDP"
	} else {
		return nil
	}
	return &info
}
