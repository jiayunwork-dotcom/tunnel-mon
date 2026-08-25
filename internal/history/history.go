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

type Record struct {
	SensorID string
	Type     string
	Time     time.Time
	Value    float64
}

type Log struct {
	mu   sync.Mutex
	f    *os.File
	path string
	size int64
}

var ErrClosed = errors.New("history: log is closed")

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

func (l *Log) Size() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.size
}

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

	if off+8 > len(payload) {
		return Record{}, false
	}
	tsNs := int64(binary.LittleEndian.Uint64(payload[off : off+8]))
	off += 8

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
