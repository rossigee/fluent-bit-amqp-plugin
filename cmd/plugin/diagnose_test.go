package main

import (
	"encoding/hex"
	"path/filepath"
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

func TestDumpUndecodableChunkWritesAndCaps(t *testing.T) {
	dir := t.TempDir()
	path, err := dumpUndecodableChunk(dir, "security.rabbitmq", []byte{0xc1, 0x01})
	if err != nil {
		t.Fatalf("dumpUndecodableChunk: %v", err)
	}
	if path == "" {
		t.Fatal("dumpUndecodableChunk returned no path for the first dump")
	}
	if strings.Contains(filepath.Base(path), "/") || !strings.HasSuffix(path, ".msgpack") {
		t.Fatalf("unexpected dump name %q", path)
	}
	for i := 1; i < maxUndecodableDumps; i++ {
		if _, err := dumpUndecodableChunk(dir, "t", []byte{0xc1}); err != nil {
			t.Fatalf("dump %d: %v", i, err)
		}
	}
	capped, err := dumpUndecodableChunk(dir, "t", []byte{0xc1})
	if err != nil {
		t.Fatalf("dump at cap: %v", err)
	}
	if capped != "" {
		t.Fatalf("dump beyond cap returned %q, want no file", capped)
	}
}
