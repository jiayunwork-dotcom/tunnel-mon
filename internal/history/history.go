// Package history provides append-only persistent storage for sensor readings.
//
// File format: a sequence of framed records, each:
//
//	[record_len uint32] [crc32 uint32] [payload ...]
//
// Payload layout:
//
//	[sensor_id_len uint16] [sensor_id ...]
//	[type_len uint16] [type ...]
//	[timestamp_ns int64]
//	[value float64]
//
// On replay, records are read sequentially. Any record with a bad CRC or
// incomplete frame stops replay (committed-prefix semantics), preserving all
// previously valid records.
package history

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"sync"
	"time"
)

// Record is a single sensor reading stored in the history file.
type Record struct {
	SensorID string
	Type     string
	Time     time.Time
	Value    float64
}

// Log is an append-only history file.
type Log struct {
	mu   sync.Mutex
	f    *os.File
	path string
	size int64
}

var ErrClosed = errors.New("history: log is closed")

// Open opens or creates a history file at path.
func Open(path string) (*Log, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("history: open: %w", err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("history: stat: %w", err)
	}
	return &Log{f: f, path: path, size: info.Size()}, nil
}

// Append writes a record to the history and syncs.
func (l *Log) Append(rec Record) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return ErrClosed
	}

	payload := encodePayload(rec)
	frame := encodeFrame(payload)

	n, err := l.f.Write(frame)
	if err != nil {
		return fmt.Errorf("history: write: %w", err)
	}
	l.size += int64(n)
	if err := l.f.Sync(); err != nil {
		return fmt.Errorf("history: sync: %w", err)
	}
	return nil
}

// Size returns the current file size in bytes.
func (l *Log) Size() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.size
}

// Close closes the history file.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// ReadAll reads all valid records from a history file. It stops at the first
// incomplete or corrupt record.
func ReadAll(path string) ([]Record, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("history: read: %w", err)
	}
	records, _ := decodeAll(data)
	return records, nil
}

// ReadAllWithTruncation is like ReadAll but also reports if trailing data was
// corrupt or incomplete.
func ReadAllWithTruncation(path string) (records []Record, wasTruncated bool, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("history: read: %w", err)
	}
	records, consumed := decodeAll(data)
	wasTruncated = consumed < len(data)
	return records, wasTruncated, nil
}

func encodePayload(rec Record) []byte {
	buf := make([]byte, 0, 64)
	buf = binary.LittleEndian.AppendUint16(buf, uint16(len(rec.SensorID)))
	buf = append(buf, rec.SensorID...)
	buf = binary.LittleEndian.AppendUint16(buf, uint16(len(rec.Type)))
	buf = append(buf, rec.Type...)
	buf = binary.LittleEndian.AppendUint64(buf, uint64(rec.Time.UnixNano()))
	buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(rec.Value))
	return buf
}

func encodeFrame(payload []byte) []byte {
	crc := crc32.ChecksumIEEE(payload)
	frame := make([]byte, 0, 8+len(payload))
	frame = binary.LittleEndian.AppendUint32(frame, uint32(len(payload)))
	frame = binary.LittleEndian.AppendUint32(frame, crc)
	frame = append(frame, payload...)
	return frame
}

func decodeAll(data []byte) ([]Record, int) {
	var records []Record
	pos := 0
	for {
		if pos+8 > len(data) {
			break
		}
		recLen := int(binary.LittleEndian.Uint32(data[pos : pos+4]))
		storedCRC := binary.LittleEndian.Uint32(data[pos+4 : pos+8])
		if pos+8+recLen > len(data) {
			break
		}
		payload := data[pos+8 : pos+8+recLen]
		if crc32.ChecksumIEEE(payload) != storedCRC {
			break
		}
		rec, ok := decodePayload(payload)
		if !ok {
			break
		}
		records = append(records, rec)
		pos += 8 + recLen
	}
	return records, pos
}

func decodePayload(payload []byte) (Record, bool) {
	if len(payload) < 2 {
		return Record{}, false
	}
	off := 0

	// sensor_id
	if off+2 > len(payload) {
		return Record{}, false
	}
	sidLen := int(binary.LittleEndian.Uint16(payload[off : off+2]))
	off += 2
	if off+sidLen > len(payload) {
		return Record{}, false
	}
	sensorID := string(payload[off : off+sidLen])
	off += sidLen

	// type
	if off+2 > len(payload) {
		return Record{}, false
	}
	typeLen := int(binary.LittleEndian.Uint16(payload[off : off+2]))
	off += 2
	if off+typeLen > len(payload) {
		return Record{}, false
	}
	typ := string(payload[off : off+typeLen])
	off += typeLen

	// timestamp
	if off+8 > len(payload) {
		return Record{}, false
	}
	tsNs := int64(binary.LittleEndian.Uint64(payload[off : off+8]))
	off += 8

	// value
	if off+8 > len(payload) {
		return Record{}, false
	}
	bits := binary.LittleEndian.Uint64(payload[off : off+8])
	value := math.Float64frombits(bits)

	return Record{
		SensorID: sensorID,
		Type:     typ,
		Time:     time.Unix(0, tsNs),
		Value:    value,
	}, true
}
