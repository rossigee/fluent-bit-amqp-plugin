package main

import (
	"encoding/hex"
	"reflect"

	"github.com/fluent/fluent-bit-go/output"
	"github.com/ugorji/go/codec"
)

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
