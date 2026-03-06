# scale_win

## English

Windows DPI scaling toolkit for getting and processing DPI scaling information in Windows systems.

### Installation

```bash
go get github.com/save-soul/scale_win
```

### Usage

```go
package main

import (
    "fmt"
    "github.com/save-soul/scale_win"
)

func main() {
    // Get the DPI scaling factor for the main display
    scale := scalewin.Scale()
    fmt.Printf("Main display scaling factor: %.2f\n", scale)
    
    // Get scaling factor with different parameters
    fmt.Printf("Desktop window scaling factor: %.2f\n", scalewin.Scale(-1))
}
```

### API Documentation

#### Functions

- `Scale(displayId ...int) float64` - Get DPI scaling factor

#### Scale Function Parameters

- No parameters: Returns the scaling factor for the main display (based on the current active window)
- `displayId[0] >= 0`: Returns the scaling factor for the specified window handle
- `displayId[0] == -1`: Returns the scaling factor for the desktop window

#### Dependencies

- `github.com/lxn/win` - Windows API wrapper library

#### License

MIT License

---

## 中文

Windows DPI 缩放工具包，用于获取和处理 Windows 系统的 DPI 缩放信息。

### 安装

```bash
go get github.com/save-soul/scale_win
```

### 使用方法

```go
package main

import (
    "fmt"
    "github.com/save-soul/scale_win"
)

func main() {
    // 获取主显示器的 DPI 缩放因子
    scale := scalewin.Scale()
    fmt.Printf("主显示器缩放因子: %.2f\n", scale)
    
    // 使用不同参数获取缩放因子
    fmt.Printf("桌面窗口缩放因子: %.2f\n", scalewin.Scale(-1))
}
```

### API 文档

#### 函数

- `Scale(displayId ...int) float64` - 获取 DPI 缩放因子

#### Scale 函数参数

- 无参数：返回主显示器的缩放因子（基于当前活动窗口）
- `displayId[0] >= 0`：返回指定窗口句柄的缩放因子
- `displayId[0] == -1`：返回桌面窗口的缩放因子

#### 依赖

- `github.com/lxn/win` - Windows API 封装库

#### 许可证

MIT 许可证
