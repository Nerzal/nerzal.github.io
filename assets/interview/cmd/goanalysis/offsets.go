package main

import (
	"encoding/binary"
	"errors"
	"unicode/utf16"
	"unicode/utf8"
)

// The editor counts UTF-16 code units, Go counts bytes; a comment with "ä" shifts everything after it.

func utf16Offset(source []byte, byteIndex int) int {
	units := 0
	for index := 0; index < byteIndex && index < len(source); {
		character, size := utf8.DecodeRune(source[index:])
		units += utf16.RuneLen(character)
		index += size
	}
	return units
}

func byteOffset(source []byte, unitIndex int) int {
	units := 0
	index := 0
	for index < len(source) && units < unitIndex {
		character, size := utf8.DecodeRune(source[index:])
		units += utf16.RuneLen(character)
		index += size
	}
	return index
}

// The bundle is a sequence of (path length, path, data length, data), lengths as uint32 big endian.

func encodeBundle(packages map[string][]byte, order []string) []byte {
	var bundle []byte
	for _, path := range order {
		bundle = binary.BigEndian.AppendUint32(bundle, uint32(len(path)))
		bundle = append(bundle, path...)
		bundle = binary.BigEndian.AppendUint32(bundle, uint32(len(packages[path])))
		bundle = append(bundle, packages[path]...)
	}
	return bundle
}

var errBundle = errors.New("corrupt export data bundle")

func decodeBundle(bundle []byte) (map[string][]byte, error) {
	packages := map[string][]byte{}
	next := func() ([]byte, bool) {
		if len(bundle) < 4 {
			return nil, false
		}
		size := int(binary.BigEndian.Uint32(bundle))
		if len(bundle) < 4+size {
			return nil, false
		}
		part := bundle[4 : 4+size]
		bundle = bundle[4+size:]
		return part, true
	}
	for len(bundle) > 0 {
		path, ok := next()
		if !ok {
			return nil, errBundle
		}
		data, ok := next()
		if !ok {
			return nil, errBundle
		}
		packages[string(path)] = data
	}
	return packages, nil
}
