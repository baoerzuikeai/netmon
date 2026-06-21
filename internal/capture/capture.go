package capture

import (
	"context"

	"github.com/baoerzuikeai/netmon/internal/model"
)

type DeviceMeta struct {
	Name        string
	Description string
	IPs         []string
}

type Sniffer interface {
	FindAllDevices() ([]DeviceMeta, error)
	Start(ctx context.Context, devicename string) (<-chan model.PacketInfo, error)
}
