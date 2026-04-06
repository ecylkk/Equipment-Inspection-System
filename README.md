<div align="center">

# ⚙️ 金鹏矿机 - 全球设备预测性维护指挥中心

**Industrial IoT Predictive Maintenance Command Center**

[![Industrial Grade](https://img.shields.io/badge/Grade-Industrial_Heavy_Duty-d4af37?style=for-the-badge&logo=industry&logoColor=white)]()
[![IoT Platform](https://img.shields.io/badge/Platform-IIoT_Enabled-00bcd4?style=for-the-badge&logo=internet-of-things&logoColor=white)]()
[![Real-time](https://img.shields.io/badge/Monitoring-Real_Time-ff6f00?style=for-the-badge&logo=grafana&logoColor=white)]()
[![Go Backend](https://img.shields.io/badge/Backend-Go_1.21+-00add8?style=for-the-badge&logo=go&logoColor=white)]()
[![Frontend](https://img.shields.io/badge/Frontend-HTML5_JS-e34f26?style=for-the-badge&logo=html5&logoColor=white)]()

[![Mining](https://img.shields.io/badge/Sector-Mining_&_Mineral_Processing-8b4513?style=flat-square&logo=mining&logoColor=white)]()
[![Predictive Maintenance](https://img.shields.io/badge/Technology-Predictive_Maintenance-4caf50?style=flat-square&logo=maintenance&logoColor=white)]()
[![ECharts](https://img.shields.io/badge/Visualization-ECharts_5.5-aa4a44?style=flat-square&logo=apache-echarts&logoColor=white)]()
[![License](https://img.shields.io/badge/License-Proprietary-1a1a1a?style=flat-square&logo=license&logoColor=white)]()

---

### 🏭 Heavy Industry Digital Transformation Solution

*Empowering Global Mining Operations with Intelligent Equipment Monitoring*

</div>

---

## 📋 项目概述 | Project Overview

本系统是金鹏矿机（JinPeng Mining Machinery）的**全球设备预测性维护指挥中心**，基于工业物联网（IIoT）技术，实现对全球多个矿区重型选矿设备的实时监控、故障预警和预测性维护。

### 🎯 核心功能

| 功能模块 | 描述 |
|---------|------|
| 🌍 **全球站点监控** | 实时监控中国、赞比亚、几内亚、智利等多个矿区 |
| ⚙️ **设备状态追踪** | 球磨机、浮选机、破碎机等重型设备实时数据 |
| 📊 **关键指标监测** | 处理量(t/h)、温度(°C)、故障评分(0-100) |
| 🚨 **智能预警系统** | 基于故障评分的自动预警机制 |
| 🗺️ **可视化大屏** | ECharts 驱动的工业级数据可视化界面 |

---

## 🏗️ 系统架构 | System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Command Center Dashboard                  │
│                      (index.html + ECharts)                  │
└─────────────────────────────────────────────────────────────┘
                              │
                              │ HTTP/WebSocket
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                     Go Backend Server                        │
│              (main.go - RESTful API Server)                  │
└─────────────────────────────────────────────────────────────┘
                              │
                              │ IIoT Protocol
                              ▼
┌─────────────────────────────────────────────────────────────┐
│              Global Mining Sites (Edge Devices)              │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐        │
│  │ 济南总部 │  │赞比亚铜矿│  │几内亚金矿│  │智利铜矿 │        │
│  │  3设备  │  │  2设备  │  │  2设备  │  │  1设备  │        │
│  └─────────┘  └─────────┘  └─────────┘  └─────────┘        │
└─────────────────────────────────────────────────────────────┘
```

---

## 🔧 技术栈 | Technology Stack

<table>
<tr>
<td align="center" width="50%">

### Backend
![Go](https://img.shields.io/badge/Go-1.21+-00add8?style=flat-square&logo=go&logoColor=white)
![HTTP Server](https://img.shields.io/badge/HTTP_Server-Standard_Library-00add8?style=flat-square)

- RESTful API 设计
- 并发数据处理
- 实时数据模拟引擎

</td>
<td align="center" width="50%">

### Frontend
![HTML5](https://img.shields.io/badge/HTML5-E34F26?style=flat-square&logo=html5&logoColor=white)
![JavaScript](https://img.shields.io/badge/JavaScript-F7DF1E?style=flat-square&logo=javascript&logoColor=black)
![ECharts](https://img.shields.io/badge/ECharts-5.5-aa4a44?style=flat-square&logo=apache-echarts)

- 工业级深色主题
- 响应式大屏设计
- 实时数据刷新

</td>
</tr>
</table>

---

## 🚀 快速开始 | Quick Start

### 环境要求

![Go Version](https://img.shields.io/badge/Go-1.21+-required?style=flat-square&logo=go)
![Node](https://img.shields.io/badge/Node.js-Optional-339933?style=flat-square&logo=node.js)

### 运行步骤

```bash
# 1. 克隆项目
git clone <repository-url>
cd JinPeng

# 2. 启动后端服务
go run main.go

# 3. 访问前端界面
# 方式一：直接在浏览器打开 index.html
# 方式二：使用 Go 服务器提供的静态文件服务（如已配置）
```

### 默认配置

| 配置项 | 值 |
|--------|-----|
| 服务端口 | `:8080` |
| 数据刷新间隔 | 5 秒 |
| API 端点 | `/api/data` |

---

## 📊 监控设备 | Monitored Equipment

### 设备类型

| 图标 | 设备类型 | 英文名称 | 监测指标 |
|:----:|---------|---------|---------|
| 🔴 | 球磨机 | Ball Mill | 处理量、温度、故障评分 |
| 🟠 | 浮选机 | Flotation Machine | 处理量、温度、故障评分 |
| 🟡 | 破碎机 | Crusher | 处理量、温度、故障评分 |

### 全球站点分布

| 站点 | 国家 | 设备数量 | 坐标 |
|------|------|:--------:|------|
| 金鹏矿机总部 | 🇨🇳 中国 | 3 | 36.65°N, 117.12°E |
| 赞比亚铜矿 | 🇿🇲 赞比亚 | 2 | 13.13°S, 27.84°E |
| 几内亚金矿 | 🇬🇳 几内亚 | 2 | 9.94°N, 9.69°W |
| 智利铜矿 | 🇨🇱 智利 | 1 | 22.50°S, 68.90°W |

---

## 📡 API 文档 | API Documentation

### 获取所有数据

```http
GET /api/data
```

**响应示例：**

```json
{
  "sites": [
    {
      "id": "jinan",
      "name": "金鹏矿机总部",
      "country": "China",
      "lat": 36.65,
      "lng": 117.12,
      "deviceCount": 3
    }
  ],
  "devices": [
    {
      "id": "JN-01",
      "name": "球磨机 A1",
      "type": "球磨机",
      "siteId": "jinan",
      "throughput": 150.5,
      "temp": 62.3,
      "faultScore": 12,
      "status": "normal"
    }
  ]
}
```

---

## 🎨 界面预览 | Interface Preview

### 设计特点

- **工业级深色主题**：采用深蓝色调，符合工业监控场景
- **科技感边框装饰**：发光边框、角落装饰元素
- **实时数据动画**：脉冲指示灯、数据闪烁效果
- **全球地图可视化**：ECharts 地图展示设备分布
- **响应式布局**：适配大屏监控和普通显示器

---

## 📈 数据模拟引擎 | Data Simulation Engine

系统内置数据模拟引擎，用于演示和测试：

- **处理量波动**：基础值 ±3% 随机漂移
- **温度变化**：平缓漂移 + 偶发飙升（8% 概率）
- **故障评分**：基于温度和运行时间的动态计算
- **状态切换**：normal ↔ warning 自动切换

---

## 🔒 安全说明 | Security Notes

![Security](https://img.shields.io/badge/Security-Enterprise_Grade-red?style=flat-square&logo=security)

- 本系统仅供内部使用
- 生产环境部署需配置 HTTPS
- 建议添加身份认证机制
- 敏感数据需加密传输

---

## 📜 开源协议 | License

![License](https://img.shields.io/badge/License-Proprietary-1a1a1a?style=flat-square)

本项目为金鹏矿机 proprietary 软件，未经授权不得复制、修改或分发。

---

## 📞 联系方式 | Contact

<div align="center">

**金鹏矿机 | JinPeng Mining Machinery**

[![Website](https://img.shields.io/badge/Website-Official_Site-00bcd4?style=flat-square&logo=google-chrome&logoColor=white)]()
[![Email](https://img.shields.io/badge/Email-Contact_Us-ea4335?style=flat-square&logo=gmail&logoColor=white)]()
[![Phone](https://img.shields.io/badge/Phone-Sales_Hotline-4caf50?style=flat-square&logo=phone&logoColor=white)]()

---

*© 2024 JinPeng Mining Machinery. All Rights Reserved.*

**Built with ⚙️ for the Mining Industry**

</div>
