package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// Device 表示一台远程监控的矿山设备
type Device struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	SiteID     string  `json:"siteId"`
	Throughput float64 `json:"throughput"` // 处理量 t/h
	Temp       float64 `json:"temp"`       // 温度 °C
	FaultScore float64 `json:"faultScore"` // 故障评分 0-100
	Status     string  `json:"status"`     // normal / warning
}

// Site 表示一个矿区/站点
type Site struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Country     string  `json:"country"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	DeviceCount int     `json:"deviceCount"`
}

// APIResponse 整合返回
type APIResponse struct {
	Sites   []Site   `json:"sites"`
	Devices []Device `json:"devices"`
}

var (
	sites   []Site
	devices []Device
	mu      sync.RWMutex
)

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func initData() {
	sites = []Site{
		{ID: "jinan", Name: "金鹏矿机总部", Country: "China", Lat: 36.65, Lng: 117.12, DeviceCount: 3},
		{ID: "zambia", Name: "赞比亚铜矿", Country: "Zambia", Lat: -13.13, Lng: 27.84, DeviceCount: 2},
		{ID: "guinea", Name: "几内亚金矿", Country: "Guinea", Lat: 9.94, Lng: -9.69, DeviceCount: 2},
		{ID: "chile", Name: "智利铜矿", Country: "Chile", Lat: -22.5, Lng: -68.9, DeviceCount: 1},
	}

	devices = []Device{
		// 济南总部 - 3台测试/展示机
		{ID: "JN-01", Name: "球磨机 A1", Type: "球磨机", SiteID: "jinan", Throughput: 150, Temp: 62, FaultScore: 12, Status: "normal"},
		{ID: "JN-02", Name: "浮选机 B1", Type: "浮选机", SiteID: "jinan", Throughput: 80, Temp: 55, FaultScore: 8, Status: "normal"},
		{ID: "JN-03", Name: "破碎机 C1", Type: "破碎机", SiteID: "jinan", Throughput: 220, Temp: 58, FaultScore: 15, Status: "normal"},
		// 赞比亚 - 2台
		{ID: "ZB-01", Name: "球磨机 A2", Type: "球磨机", SiteID: "zambia", Throughput: 180, Temp: 68, FaultScore: 22, Status: "normal"},
		{ID: "ZB-02", Name: "破碎机 C2", Type: "破碎机", SiteID: "zambia", Throughput: 200, Temp: 65, FaultScore: 18, Status: "normal"},
		// 几内亚 - 2台
		{ID: "GN-01", Name: "浮选机 B2", Type: "浮选机", SiteID: "guinea", Throughput: 90, Temp: 52, FaultScore: 10, Status: "normal"},
		{ID: "GN-02", Name: "球磨机 A3", Type: "球磨机", SiteID: "guinea", Throughput: 160, Temp: 70, FaultScore: 25, Status: "normal"},
		// 智利 - 1台
		{ID: "CL-01", Name: "破碎机 C3", Type: "破碎机", SiteID: "chile", Throughput: 250, Temp: 60, FaultScore: 20, Status: "normal"},
	}
}

func simulateLoop() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		mu.Lock()
		for i := range devices {
			d := &devices[i]

			// 处理量：基础值附近 +/- 3% 漂移
			d.Throughput = round1(clamp(d.Throughput+(rand.Float64()*2-1)*5, 50, 300))

			// 温度：平缓漂移，偶尔飙升
			tempDrift := (rand.Float64()*2 - 1) * 2
			if rand.Float64() < 0.08 { // 8% 概率温度飙高
				d.Temp = round1(85 + rand.Float64()*10)
			} else {
				d.Temp = round1(clamp(d.Temp+tempDrift, 40, 78))
			}

			// 故障评分：缓慢漂移，温度高时评分飙升
			scoreDrift := (rand.Float64()*2 - 1) * 3
			if d.Temp > 82 {
				scoreDrift += 15 + rand.Float64()*10
			}
			d.FaultScore = round1(clamp(d.FaultScore+scoreDrift, 0, 100))

			// 状态判定：故障评分 > 60 或 温度 > 82
			if d.FaultScore > 60 || d.Temp > 82 {
				d.Status = "warning"
			} else {
				d.Status = "normal"
			}
		}
		mu.Unlock()
	}
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func handleDevices(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	resp := APIResponse{
		Sites:   sites,
		Devices: devices,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	initData()
	go simulateLoop()

	http.HandleFunc("/api/devices", corsMiddleware(handleDevices))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	port := "8080"
	fmt.Printf("🏭 金鹏矿机 - 全球边缘网关模拟器已启动\n")
	fmt.Printf("📡 数据接口: http://localhost:%s/api/devices\n", port)
	fmt.Printf("📊 站点: %d 个 | 设备: %d 台\n", len(sites), len(devices))
	fmt.Printf("⏱  刷新周期: 5 秒\n")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Printf("❌ 服务器启动失败: %v\n", err)
	}
}
