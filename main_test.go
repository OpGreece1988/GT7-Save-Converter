// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func syntheticOnline(names []string) []byte {
	var b bytes.Buffer
	for _, n := range names {
		body := []byte{'T', 'E', 'S', 'T', 0, 1, 7}
		h := make([]byte, 12)
		binary.LittleEndian.PutUint32(h, uint32(len(body)))
		copy(h[4:], n)
		b.Write(h)
		b.Write(body)
	}
	b.Write(make([]byte, 4))
	return b.Bytes()
}
func syntheticOffline(count int) []byte {
	var b bytes.Buffer
	for i := 0; i < count; i++ {
		n := fmt.Sprintf("FAKE%03d", i)
		if i < len(essential) {
			n = essential[i]
		}
		body := []byte{'T', 'E', 'S', 'T', 0, 2, 9}
		h := make([]byte, 56)
		binary.LittleEndian.PutUint32(h, uint32(i))
		binary.LittleEndian.PutUint32(h[8:], 1)
		binary.LittleEndian.PutUint32(h[12:], uint32(len(body)))
		copy(h[24:], n)
		b.Write(h)
		b.Write(body)
	}
	return b.Bytes()
}
func TestMergeLayouts(t *testing.T) {
	src, n, e := online(syntheticOnline(essential))
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []int{38, 42} {
		target, e := offline(syntheticOffline(c))
		if e != nil {
			t.Fatal(e)
		}
		b, r, e := merge(src, target, n)
		if e != nil {
			t.Fatal(e)
		}
		result, e := offline(b)
		if e != nil {
			t.Fatal(e)
		}
		if len(r.Migrated) != len(essential) || len(result) != c {
			t.Fatal("unexpected record count")
		}
		for i, s := range result {
			if i < len(essential) {
				if !bytes.Equal(s.body, src[s.name].body) {
					t.Fatal("online body not preserved")
				}
			} else if !bytes.Equal(s.body, target[i].body) {
				t.Fatal("template body not preserved")
			}
		}
	}
}
func TestRejectInvalid(t *testing.T) {
	if _, _, e := online(syntheticOnline(essential[1:])); e == nil {
		t.Fatal("missing garage accepted")
	}
	a := syntheticOnline(essential)
	if _, _, e := online(a[:len(a)-4]); e == nil {
		t.Fatal("unterminated source accepted")
	}
	if _, e := offline(syntheticOffline(37)); e == nil {
		t.Fatal("unknown template accepted")
	}
	b := syntheticOffline(42)
	if _, e := offline(b[:len(b)-1]); e == nil {
		t.Fatal("truncated template accepted")
	}
	src, n, _ := online(syntheticOnline(essential))
	target, _ := offline(syntheticOffline(42))
	g := src["GARAGE"]
	g.body = append([]byte(nil), g.body...)
	g.body[0] = 'X'
	src["GARAGE"] = g
	if _, _, e := merge(src, target, n); e == nil {
		t.Fatal("incompatible body accepted")
	}
}
