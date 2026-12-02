package wal

import (
	"bufio"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"sync"
)

var (
	ErrCorruptRecord = errors.New("wal: corrupt record")
	ErrClosed        = errors.New("wal: closed")
	ErrRecordTooLarge = errors.New("wal: record exceeds maximum size")
)

const (
	headerSize     = 8
	maxRecordSize  = 64 << 20
)

type DiskWAL struct {
	mu     sync.Mutex
	file   *os.File
	closed bool
}

func Open(path string) (*DiskWAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}

	w := &DiskWAL{file: f}
	if err := w.recoverTail(); err != nil {
		_ = f.Close()
		return nil, err
	}
	return w, nil
}

func (w *DiskWAL) Append(data []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return ErrClosed
	}
	if len(data) > maxRecordSize {
		return ErrRecordTooLarge
	}

	record := make([]byte, headerSize+len(data))
	binary.BigEndian.PutUint32(record[0:4], uint32(len(data)))
	binary.BigEndian.PutUint32(record[4:8], crc32.ChecksumIEEE(data))
	copy(record[headerSize:], data)

	n, err := w.file.Write(record)
	if err != nil {
		return err
	}
	if n != len(record) {
		return io.ErrShortWrite
	}
	return w.file.Sync()
}

func (w *DiskWAL) ReadAll() ([][]byte, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil, ErrClosed
	}
	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	reader := bufio.NewReader(w.file)
	var records [][]byte
	for {
		header := make([]byte, headerSize)
		_, err := io.ReadFull(reader, header)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ErrCorruptRecord
		}

		length := binary.BigEndian.Uint32(header[0:4])
		if length > maxRecordSize {
			return nil, ErrCorruptRecord
		}
		expectedCRC := binary.BigEndian.Uint32(header[4:8])
		data := make([]byte, int(length))
		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, ErrCorruptRecord
		}
		if crc32.ChecksumIEEE(data) != expectedCRC {
			return nil, ErrCorruptRecord
		}
		records = append(records, data)
	}
	return records, nil
}

func (w *DiskWAL) recoverTail() error {
	if _, err := w.file.Seek(0, io.SeekStart); err != nil {
		return err
	}

	var offset int64
	for {
		header := make([]byte, headerSize)
		_, err := io.ReadFull(w.file, header)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return w.truncate(offset)
		}

		length := binary.BigEndian.Uint32(header[0:4])
		if length > maxRecordSize {
			return ErrCorruptRecord
		}
		expectedCRC := binary.BigEndian.Uint32(header[4:8])
		data := make([]byte, int(length))
		if _, err := io.ReadFull(w.file, data); err != nil {
			return w.truncate(offset)
		}
		if crc32.ChecksumIEEE(data) != expectedCRC {
			return ErrCorruptRecord
		}
		offset += int64(headerSize) + int64(length)
	}
	return nil
}

func (w *DiskWAL) truncate(offset int64) error {
	if err := w.file.Truncate(offset); err != nil {
		return err
	}
	_, err := w.file.Seek(0, io.SeekEnd)
	return err
}

func (w *DiskWAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}
	w.closed = true
	return w.file.Close()
}
