package main

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestDiagnoseChunkValidFirstValue(t *testing.T) {
	// msgpack fixarray of one positive fixint: 0x91 0x01
	result, head := diagnoseChunk([]byte{0x91, 0x01})
	if result != "decoded" {
		t.Fatalf("diagnoseChunk(valid) result = %q, want %q", result, "decoded")
	}
	if head != "9101" {
		t.Fatalf("diagnoseChunk(valid) head = %q, want %q", head, "9101")
	}
}

func TestDiagnoseChunkReportsDecodeError(t *testing.T) {
	// 0xc1 is the one msgpack byte that is never used, so decoding must fail.
	result, _ := diagnoseChunk([]byte{0xc1})
	if result == "decoded" || result == "" {
		t.Fatalf("diagnoseChunk(invalid) result = %q, want a decode error", result)
	}
}

func TestDiagnoseChunkHeadIsCappedAt64Bytes(t *testing.T) {
	chunk := make([]byte, 200)
	chunk[0] = 0x91
	chunk[1] = 0x01
	_, head := diagnoseChunk(chunk)
	raw, err := hex.DecodeString(head)
	if err != nil {
		t.Fatalf("head is not hex: %v", err)
	}
	if len(raw) != 64 {
		t.Fatalf("head length = %d bytes, want 64", len(raw))
	}
	if !strings.HasPrefix(head, "9101") {
		t.Fatalf("head = %q, want prefix 9101", head)
	}
}
