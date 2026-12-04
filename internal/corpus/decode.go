package corpus

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"fmt"
	"io"
)

// A response body is not always the text the server meant to send.
//
// Go's transport decompresses gzip only when the response carries a
// Content-Encoding header. A site behind a caching layer can serve gzip bytes
// with that header stripped, and the transport then hands the caller the
// compressed stream as if it were the body. Extraction sees bytes that are
// not HTML, the html parser salvages whatever text it can, and a body-gate that
// only counts letters accepts the wreckage: a real corpus run stored one page as
// 116 chunks of gzip, with the gzip magic still at the front of the first chunk.
//
// Sniffing the container is the fix, not trusting the header. The magic bytes
// are unambiguous, and a legitimate HTML page never starts with them.

// maxDecodedBytes bounds what a compressed body may expand to, so a small
// gzip bomb cannot turn a 64 MB limit into an unbounded allocation.
const maxDecodedBytes = 256 << 20

// decodeBody returns the decompressed form of body when it is a compressed
// container, and body unchanged otherwise.
//
// contentEncoding is the response header. It is only a hint: the magic bytes
// decide. A body whose header claims gzip but whose bytes are plain is returned
// as it is, because the honest reading of a corrupt header is the bytes.
func decodeBody(body []byte, contentEncoding string) ([]byte, error) {
	switch {
	case len(body) >= 2 && body[0] == 0x1f && body[1] == 0x8b:
		out, err := gunzip(body)
		if err != nil {
			return nil, fmt.Errorf("decode gzip body: %w", err)
		}
		return out, nil
	case len(body) >= 2 && body[0] == 0x78 && (body[1] == 0x01 || body[1] == 0x9c || body[1] == 0xda):
		out, err := unzlib(body)
		if err != nil {
			return nil, fmt.Errorf("decode zlib body: %w", err)
		}
		return out, nil
	}
	_ = contentEncoding
	return body, nil
}

// gunzip inflates a gzip stream under the decoded-size bound.
func gunzip(body []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer func() { _ = zr.Close() }()
	return readDecoded(zr)
}

// unzlib inflates a zlib stream under the decoded-size bound.
func unzlib(body []byte) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer func() { _ = zr.Close() }()
	return readDecoded(zr)
}

func readDecoded(r io.Reader) ([]byte, error) {
	out, err := io.ReadAll(io.LimitReader(r, maxDecodedBytes+1))
	if err != nil {
		return nil, err
	}
	if len(out) > maxDecodedBytes {
		return nil, fmt.Errorf("decoded body exceeds %d bytes", maxDecodedBytes)
	}
	return out, nil
}
