package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

type ParserState int

var Separator = []byte("\r\n")

const (
	ParserInit ParserState = iota
	ParserHeader
	ParserDone
	ParserError
)

var ErrMalformedRequestLine = fmt.Errorf("request line is malformed")

type RequestLine struct {
	Method  string
	Target  string
	HttpVersion string
}

func ParseRequestLine(data []byte) (*RequestLine, int, error) {
	sep_idx := bytes.Index(data, Separator)
	if sep_idx == -1 {
		return nil, 0, nil
	}
	parts := bytes.Split(data[:sep_idx], []byte(" "))
	if len(parts) != 3 {
		return nil, 0, ErrMalformedRequestLine
	}
	http_version_data := parts[2]
	http_parts := bytes.Split(http_version_data, []byte("/"))
	if len(http_parts) != 2 {
		return nil, 0, errors.Join(
			ErrMalformedRequestLine,
			fmt.Errorf("malformed http version notation"),
		)
	}
	rl := &RequestLine{
		Method: string(parts[0]),
		Target: string(parts[1]),
		HttpVersion: string(http_parts[1]),
	}
	return rl, sep_idx + len(Separator), nil
}

type Request struct {
	RequestLine *RequestLine
	state       ParserState
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
outer:
	for {
		current_data := data[read:]
		switch r.state {
		case ParserDone:
			break outer
		case ParserError:
			return 0, fmt.Errorf("parser is in error state")
		case ParserInit:
			rl, n, err := ParseRequestLine(current_data)
			if err != nil {
				r.state = ParserError
				return 0, err
			}
			if n == 0 {
				break outer
			}
			read += n
			r.RequestLine = rl
			r.state = ParserDone
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return (r.state == ParserDone) || (r.state == ParserError)
}

func NewRequest() *Request {
	return &Request{
		state: ParserInit,
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := NewRequest()
	buf := make([]byte, 1024)
	bufIdx := 0
	for !request.done() {
		n, err := reader.Read(buf[bufIdx:])
		if err != nil {
			return nil, err
		}
		bufIdx += n
		parse_n, err := request.parse(buf[:bufIdx])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[parse_n:bufIdx])
		bufIdx -= parse_n
	}	
	return request, nil
}
