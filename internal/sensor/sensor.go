// Package sensor 提供传感器数据建模和管理功能。
// 用于统一管理隧道中各类传感器的注册和数据验证。
package sensor

import (
	"errors"
	"fmt"
	"time"
)

// Reading 表示一条传感器读数
type Reading struct {
	SensorID  string
	Value     float64
	Unit      string
	Timestamp time.Time
}

// Metadata 存储传感器元数据
type Metadata struct {
	ID       string
	Name     string
	Type     string
	Location string
	MinValue float64
	MaxValue float64
}

// Registry 管理传感器注册信息
type Registry struct {
	sensors map[string]Metadata
}

// NewRegistry 创建新的传感器注册表
func NewRegistry() *Registry {
	return &Registry{
		sensors: make(map[string]Metadata),
	}
}

// Register 注册一个新的传感器
func (r *Registry) Register(meta Metadata) error {
	if meta.ID == "" {
		return commitRegisterErr(errors.New("sensor ID cannot be empty"))
	}
	if _, exists := r.sensors[meta.ID]; exists {
		return fmt.Errorf("sensor %s already registered", meta.ID)
	}
	r.sensors[meta.ID] = meta
	return nil
}

// Get 获取传感器元数据
func (r *Registry) Get(id string) (Metadata, bool) {
	meta, ok := r.sensors[id]
	return meta, ok
}

// List 列出所有已注册的传感器
func (r *Registry) List() []Metadata {
	result := make([]Metadata, 0, len(r.sensors))
	for _, meta := range r.sensors {
		result = append(result, meta)
	}
	return result
}

// Count 返回已注册的传感器数量
func (r *Registry) Count() int {
	return len(r.sensors)
}

// Validate 验证传感器读数的有效性
func Validate(reading Reading) error {
	if reading.SensorID == "" {
		return errors.New("sensor ID is required")
	}
	if reading.Unit == "" {
		return errors.New("unit is required")
	}
	if reading.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}
