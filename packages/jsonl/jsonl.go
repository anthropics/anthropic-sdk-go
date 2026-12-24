package jsonl

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Stream[T any] struct {
	rc  io.ReadCloser
	scn *bufio.Scanner
	cur T
	err error
}

func NewStream[T any](res *http.Response, err error) *Stream[T] {
	if err != nil {
		return &Stream[T]{err: err}
	}

	if res == nil || res.Body == nil {
		return &Stream[T]{err: fmt.Errorf("No streaming response body")}
	}

	scn := bufio.NewScanner(res.Body)
	scn.Buffer(nil, bufio.MaxScanTokenSize<<9)
	scn.Split(func(data []byte, atEOF bool) (int, []byte, error) {
		// A line that a failed read cut off is not a line, and Err reports the read's error.
		if scn.Err() != nil && bytes.IndexByte(data, '\n') < 0 {
			return 0, nil, nil
		}
		return bufio.ScanLines(data, atEOF)
	})
	return &Stream[T]{
		rc:  res.Body,
		scn: scn,
		err: err,
	}
}

func (s *Stream[T]) Next() bool {
	if s.err != nil {
		return false
	}

	if !s.scn.Scan() {
		if err := s.scn.Err(); err != nil {
			s.err = err
		}
		return false
	}

	line := s.scn.Bytes()
	var nxt T
	s.err = json.Unmarshal(line, &nxt)
	s.cur = nxt
	return s.err == nil
}

func (s *Stream[T]) Current() T {
	return s.cur
}

func (s *Stream[T]) Err() error {
	return s.err
}

func (s *Stream[T]) Close() error {
	if s.rc == nil {
		return nil
	}
	return s.rc.Close()
}
