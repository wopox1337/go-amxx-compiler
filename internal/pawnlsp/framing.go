package pawnlsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxHeaderBytes = 8 << 10
const maxMessageBytes = 2 << 20

func readMessage(r *bufio.Reader) ([]byte, error) {
	headerBytes, size := 0, -1
	for {
		line, err := r.ReadSlice('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && headerBytes == 0 && len(line) == 0 {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("incomplete or oversized LSP header: %w", err)
		}
		headerBytes += len(line)
		if headerBytes > maxHeaderBytes || !strings.HasSuffix(string(line), "\r\n") {
			return nil, errors.New("invalid or oversized LSP header")
		}
		field := string(line[:len(line)-2])
		if field == "" {
			break
		}
		name, value, ok := strings.Cut(field, ":")
		if !ok || name == "" || strings.TrimSpace(name) != name {
			return nil, errors.New("invalid LSP header field")
		}
		if !strings.EqualFold(name, "Content-Length") {
			continue
		}
		if size >= 0 {
			return nil, errors.New("duplicate LSP Content-Length")
		}
		value = strings.TrimSpace(value)
		for _, c := range value {
			if c < '0' || c > '9' {
				return nil, errors.New("invalid LSP Content-Length")
			}
		}
		n, err := strconv.Atoi(value)
		if err != nil || n <= 0 || n > maxMessageBytes {
			return nil, errors.New("invalid or oversized LSP Content-Length")
		}
		size = n
	}
	if size < 0 {
		return nil, errors.New("missing LSP Content-Length")
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, fmt.Errorf("incomplete LSP message: %w", err)
	}
	return body, nil
}

func writeMessage(w *bufio.Writer, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		return err
	}
	if _, err := w.Write(body); err != nil {
		return err
	}
	return w.Flush()
}
