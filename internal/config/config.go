package config

import (
	"flag"
	"fmt"
	"strings"
)

// Algorithm 表示负载均衡算法类型
type Algorithm string

const (
	RoundRobin         Algorithm = "round-robin"
	WeightedRoundRobin Algorithm = "weighted-round-robin"
	LeastConnections   Algorithm = "least-connections"
)

// BackendEntry 表示从命令行解析的单个后端配置
type BackendEntry struct {
	URL    string
	Weight int
}

// Config 保存负载均衡器的所有配置
type Config struct {
	Port        int
	Backends    []BackendEntry
	Algorithm   Algorithm
	HealthCheck HealthCheckConfig
}

// HealthCheckConfig 健康检查相关配置
type HealthCheckConfig struct {
	IntervalSeconds  int
	Path             string
	FailThreshold    int
	RecoverThreshold int
}

// Parse 从命令行参数解析配置。
// backends 格式：逗号分隔的 URL 列表，如 "http://localhost:8081,http://localhost:8082"
// 支持带权重格式："http://localhost:8081#3,http://localhost:8082#1"（# 后为权重，默认 1）
func Parse() (*Config, error) {
	var (
		port           int
		backendsStr    string
		algorithm      string
		healthInterval int
		healthPath     string
		failThresh     int
		recoverThresh  int
	)

	flag.IntVar(&port, "port", 3030, "负载均衡器监听端口")
	flag.StringVar(&backendsStr, "backends", "", "后端服务器列表（必填），格式: url[#weight],url[#weight],...")
	flag.StringVar(&algorithm, "algorithm", "round-robin", "均衡算法: round-robin, weighted-round-robin, least-connections")
	flag.IntVar(&healthInterval, "health-interval", 10, "健康检查间隔（秒）")
	flag.StringVar(&healthPath, "health-path", "/", "健康检查路径")
	flag.IntVar(&failThresh, "health-fail-threshold", 3, "连续失败 N 次标记下线")
	flag.IntVar(&recoverThresh, "health-recover-threshold", 2, "连续成功 N 次标记上线")
	flag.Parse()

	if backendsStr == "" {
		return nil, fmt.Errorf("必须通过 -backends 指定至少一个后端服务器")
	}

	backends, err := parseBackends(backendsStr)
	if err != nil {
		return nil, fmt.Errorf("解析后端列表失败: %w", err)
	}

	algo := Algorithm(algorithm)
	switch algo {
	case RoundRobin, WeightedRoundRobin, LeastConnections:
		// valid
	default:
		return nil, fmt.Errorf("不支持的算法: %s", algorithm)
	}

	return &Config{
		Port:      port,
		Backends:  backends,
		Algorithm: algo,
		HealthCheck: HealthCheckConfig{
			IntervalSeconds:  healthInterval,
			Path:             healthPath,
			FailThreshold:    failThresh,
			RecoverThreshold: recoverThresh,
		},
	}, nil
}

// parseBackends 解析 "url[#weight],url[#weight],..." 格式的后端列表
func parseBackends(raw string) ([]BackendEntry, error) {
	parts := strings.Split(raw, ",")
	entries := make([]BackendEntry, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		entry := BackendEntry{Weight: 1}

		// 权重格式：URL#weight（用 # 分隔以避免与 URL 端口冲突）
		if idx := strings.LastIndex(part, "#"); idx != -1 {
			weightStr := part[idx+1:]
			var weight int
			if _, err := fmt.Sscanf(weightStr, "%d", &weight); err == nil && weight > 0 {
				entry.Weight = weight
				part = part[:idx]
			}
		}

		entry.URL = part
		entries = append(entries, entry)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("未提供有效的后端地址")
	}

	return entries, nil
}
