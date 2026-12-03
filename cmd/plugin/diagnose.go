package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"time"

	"github.com/fluent/fluent-bit-go/output"
	"github.com/ugorji/go/codec"
)

// undecodableDir holds raw copies of chunks the decoder rejects, for offline
// inspection. maxUndecodableDumps caps how many are kept.
const (
	undecodableDir      = "/var/lib/fluent-bit/undecodable"
	maxUndecodableDumps = 20
)

var unsafeNameChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// dumpUndecodableChunk writes a copy of an undecodable chunk into dir and returns
// its path. It returns an empty path and no error once maxUndecodableDumps files
// exist, so a failing stream cannot fill the disk.
func dumpUndecodableChunk(dir, tag string, chunk []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create dump dir: %w", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read dump dir: %w", err)
	}
	if len(entries) >= maxUndecodableDumps {
		return "", nil
	}
	name := fmt.Sprintf("%d-%s.msgpack", time.Now().UnixNano(), unsafeNameChars.ReplaceAllString(tag, "_"))
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, chunk, 0o600); err != nil {
		return "", fmt.Errorf("write dump: %w", err)
	}
	return path, nil
}

// diagnoseChunk decodes the first msgpack value of a flush chunk with the same
// timestamp extension the Fluent Bit Go decoder uses. It returns the decode error
// text, or "decoded" when the first value parses, and the first bytes of the chunk
// in hex. The Go decoder reports only a code and discards the error, so this is
// what names the failure.
func diagnoseChunk(chunk []byte) (string, string) {
	handle := new(codec.MsgpackHandle)
	result := "decoded"
	if err := handle.SetBytesExt(reflect.TypeOf(output.FLBTime{}), 0, &output.FLBTime{}); err != nil {
		result = "set timestamp extension: " + err.Error()
	} else {
		var first interface{}
		if err := codec.NewDecoderBytes(chunk, handle).Decode(&first); err != nil {
			result = err.Error()
		}
	}

	head := chunk
	if len(head) > 64 {
		head = head[:64]
	}
	return result, hex.EncodeToString(head)
}
