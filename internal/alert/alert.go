// Package alert 提供隧道异常告警管理功能。
// 支持多级别告警和阈值配置。
package alert

import (
	"fmt"
	"time"
)

// Level 表示告警级别
type Level int

const (
	// LevelInfo 信息级别
	LevelInfo Level = iota
	// LevelWarning 警告级别
	LevelWarning
	// LevelCritical 严重级别
	LevelCritical
)

// String 返回告警级别的字符串表示
func (l Level) String() string {
	switch l {
	case LevelInfo:
		return "INFO"
	case LevelWarning:
		return "WARNING"
	case LevelCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

// Alert 表示一条告警信息
type Alert struct {
	Level     Level
	Source    string
	Message   string
	Timestamp time.Time
}

// String 返回告警的格式化字符串
func (a Alert) String() string {
	return fmt.Sprintf("[%s] %s: %s (%s)", a.Level, a.Source, a.Message, a.Timestamp.Format(time.RFC3339))
}

// Threshold 定义传感器阈值配置
type Threshold struct {
	Warning  float64
	Critical float64
}

// Manager 管理告警规则和阈值
type Manager struct {
	thresholds map[string]Threshold
}

// NewManager 创建新的告警管理器
func NewManager() *Manager {
	return &Manager{
		thresholds: make(map[string]Threshold),
	}
}

// SetThreshold 设置指定传感器的告警阈值
func (m *Manager) SetThreshold(sensor string, warning, critical float64) {
	m.thresholds[sensor] = Threshold{
		Warning:  warning,
		Critical: critical,
	}
}

// GetThreshold 获取指定传感器的告警阈值
func (m *Manager) GetThreshold(sensor string) (Threshold, bool) {
	t, ok := m.thresholds[sensor]
	return t, ok
}

// Check 检查传感器读数是否超过阈值，返回产生的告警列表
func (m *Manager) Check(sensor string, value float64, now time.Time) []Alert {
	var alerts []Alert
	t, ok := m.thresholds[sensor]
	if !ok {
		return alerts
	}

	if value >= t.Critical {
		alerts = append(alerts, Alert{
			Level:     LevelCritical,
			Source:    sensor,
			Message:   fmt.Sprintf("value %.2f exceeds critical threshold %.2f", value, t.Critical),
			Timestamp: now,
		})
	} else if value >= t.Warning {
		alerts = append(alerts, Alert{
			Level:     LevelWarning,
			Source:    sensor,
			Message:   fmt.Sprintf("value %.2f exceeds warning threshold %.2f", value, t.Warning),
			Timestamp: now,
		})
	}

	return alerts
}

// CheckMultiple 批量检查多个传感器读数
func (m *Manager) CheckMultiple(readings map[string]float64, now time.Time) []Alert {
	var alerts []Alert
	for sensor, value := range readings {
		alerts = append(alerts, m.Check(sensor, value, now)...)
	}
	return alerts
}
