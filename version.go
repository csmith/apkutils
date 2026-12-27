package apkutils

import (
	"fmt"
	"strconv"
	"strings"
)

// ValidVersion reports whether v is a version apk accepts
func ValidVersion(v string) bool {
	_, ok := parseApkVersion(v)
	return ok
}

// CompareVersions orders two versions.
// It returns an error if either version is invalid.
func CompareVersions(a, b string) (int, error) {
	x, ok := parseApkVersion(a)
	if !ok {
		return 0, fmt.Errorf("invalid version: %q", a)
	}
	y, ok := parseApkVersion(b)
	if !ok {
		return 0, fmt.Errorf("invalid version: %q", b)
	}
	return compareApkVersions(x, y), nil
}

// apkPartKind orders the parts of a version. Where two versions first differ
// in kind, the lower kind is the newer version, except that a pre-release
// suffix is older than anything else.
type apkPartKind int

const (
	apkNumber apkPartKind = iota
	apkLetter
	apkSuffix
	apkSuffixNumber
	apkHash
	apkRevision
	apkEnd
)

type apkPart struct {
	kind   apkPartKind
	text   string
	number uint64
}

// Suffixes from oldest to newest
var apkSuffixes = []string{"alpha", "beta", "pre", "rc", "cvs", "svn", "git", "hg", "p"}

const apkFirstPostRelease = 4

func (p apkPart) preRelease() bool {
	return p.kind == apkSuffix && p.number < apkFirstPostRelease
}

const (
	digitChars = "0123456789"
	lowerChars = "abcdefghijklmnopqrstuvwxyz"
	hexChars   = "0123456789abcdef"
)

// parseApkVersion splits a version into parts.
//
//	number{.number}[letter]{_suffix[number]}[~hash][-r number]
func parseApkVersion(v string) ([]apkPart, bool) {
	var parts []apkPart
	rest := v

	take := func(kind apkPartKind, chars string) bool {
		end := len(rest) - len(strings.TrimLeft(rest, chars))
		part := apkPart{kind: kind, text: rest[:end]}
		rest = rest[end:]
		switch kind {
		case apkNumber, apkSuffixNumber, apkRevision:
			n, err := strconv.ParseUint(part.text, 10, 64)
			if err != nil {
				return false
			}
			part.number = n
		case apkSuffix:
			rank := apkSuffixRank(part.text)
			if rank < 0 {
				return false
			}
			part.number = uint64(rank)
		}
		parts = append(parts, part)
		return part.text != ""
	}
	skip := func(prefix string) bool {
		found := strings.HasPrefix(rest, prefix)
		rest = strings.TrimPrefix(rest, prefix)
		return found
	}
	next := func(chars string) bool {
		return rest != "" && strings.IndexByte(chars, rest[0]) >= 0
	}

	if !take(apkNumber, digitChars) {
		return nil, false
	}
	for skip(".") {
		if !take(apkNumber, digitChars) {
			return nil, false
		}
	}
	if next(lowerChars) {
		parts = append(parts, apkPart{kind: apkLetter, text: rest[:1]})
		rest = rest[1:]
	}
	for skip("_") {
		if !take(apkSuffix, lowerChars) {
			return nil, false
		}
		if next(digitChars) && !take(apkSuffixNumber, digitChars) {
			return nil, false
		}
	}
	if skip("~") && !take(apkHash, hexChars) {
		return nil, false
	}
	if skip("-r") && !take(apkRevision, digitChars) {
		return nil, false
	}
	return append(parts, apkPart{kind: apkEnd}), rest == ""
}

func apkSuffixRank(name string) int {
	for i, s := range apkSuffixes {
		if s == name {
			return i
		}
	}
	return -1
}

func compareApkVersions(a, b []apkPart) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if c := compareApkParts(a[i], b[i], i == 0); c != 0 {
			return c
		}
	}
	return 0
}

func compareApkParts(a, b apkPart, first bool) int {
	if a.kind != b.kind {
		if a.preRelease() || (!b.preRelease() && a.kind > b.kind) {
			return -1
		}
		return 1
	}
	switch a.kind {
	case apkLetter, apkHash:
		return strings.Compare(a.text, b.text)
	case apkNumber:
		if !first && (a.text[0] == '0' || b.text[0] == '0') {
			return strings.Compare(a.text, b.text)
		}
	}
	switch {
	case a.number < b.number:
		return -1
	case a.number > b.number:
		return 1
	}
	return 0
}
