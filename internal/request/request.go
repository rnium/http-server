package request

import "io"

type RequestLine struct {
	Method  string
	Target  string
	Version string
}

type Request struct {
	RequestLine *RequestLine
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	return nil, nil
}