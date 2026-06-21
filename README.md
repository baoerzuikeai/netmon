### 目录结构

```text
netmon/
├── cmd/
│   └── netmon/               # 程序的唯一入口
│       └── main.go           # 核心职责：加载配置、初始化各模块、启动 goroutine 并连接 Channel
├── internal/                 # 私有业务代码（利用 Go 的可见性规则，防止内部包被滥用）
│   ├── model/                # 1. 核心模型：定义贯穿整个系统的数据结构 (如 TrafficStat, PacketInfo)
│   ├── capture/              # 2. 抓包层：封装 gopacket，对外只暴露标准接口
│   ├── process/              # 3. 进程层：封装 gopsutil，负责把 IP:Port 映射为 PID 和进程名
│   ├── engine/               # 4. 统计引擎：系统的“大脑”，整合 capture 和 process 的数据进行累加、排序
│   └── tui/                  # 5. 交互界面：基于 Bubble Tea 的终端界面
│       ├── model.go          # 定义 UI 包含哪些组件和状态
│       ├── update.go         # 负责接收按键事件和 Engine 传来的新数据
│       ├── view.go           # 纯渲染逻辑 (Lip Gloss 样式)
│       └── style.go          # 集中管理颜色、边框等视觉规范
├── pkg/                      # 公共工具箱：与业务无关的纯函数 (如 ByteCountIEC 字节单位换算、IP 校验)
├── build/                    # 构建与发布：存放 Makefile 或脚本，专门用来解决 CGO 跨平台编译的痛点
├── go.mod
└── go.sum
``` 

### 依赖
