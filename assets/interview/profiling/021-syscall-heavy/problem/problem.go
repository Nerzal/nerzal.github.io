// Package problem writes and reads fixed-size log records, once with one system call per record and once through a buffer.
package problem

import (
	"bufio"
	"io"
	"strconv"
)

const recordSize = 32

func appendRecord(buffer []byte, index int) []byte {
	buffer = buffer[:0]
	buffer = strconv.AppendInt(buffer, int64(index), 10)
	for len(buffer) < recordSize-1 {
		buffer = append(buffer, '.')
	}
	return append(buffer, '\n')
}

// WriteRecords hands every record to the writer on its own. On an *os.File that is one write system call per record.
func WriteRecords(writer io.Writer, count int) error {
	buffer := make([]byte, 0, recordSize)
	for index := range count {
		if _, err := writer.Write(appendRecord(buffer, index)); err != nil {
			return err
		}
	}
	return nil
}

// WriteRecordsBuffered collects records in 64 KiB chunks, so the file sees one write per chunk.
func WriteRecordsBuffered(writer io.Writer, count int) error {
	buffered := bufio.NewWriterSize(writer, 64<<10)
	if err := WriteRecords(buffered, count); err != nil {
		return err
	}
	return buffered.Flush()
}

// CountRecords reads in record-sized pieces. On an *os.File that is one read system call per record.
func CountRecords(reader io.Reader) (int, error) {
	buffer := make([]byte, recordSize)
	total := 0
	for {
		read, err := io.ReadFull(reader, buffer)
		if read == recordSize {
			total++
		}
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return total, nil
			}
			return total, err
		}
	}
}

// CountRecordsBuffered reads the same file through a 64 KiB buffer.
func CountRecordsBuffered(reader io.Reader) (int, error) {
	return CountRecords(bufio.NewReaderSize(reader, 64<<10))
}
