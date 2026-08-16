// Package digest fingerprints a file's contents.
//
// The fingerprint is a short hex string, so a manifest stays readable and two
// files with the same contents can be spotted without opening either of them
// again.
package digest

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"sort"
	"strings"

	"kuaizhao/internal/errs"
)

// Width is how many hex characters a fingerprint carries.
const Width = 12

// Of fingerprints a run of bytes.
func Of(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:Width]
}

// OfString fingerprints a string.
func OfString(text string) string {
	return Of([]byte(text))
}

// OfReader fingerprints everything a reader hands over.
func OfReader(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", errs.Wrap(errs.CodeIO, err, "read the contents to fingerprint")
	}
	return hex.EncodeToString(h.Sum(nil))[:Width], nil
}

// OfFile fingerprints a file on disk.
func OfFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", errs.Wrap(errs.CodeIO, err, "open %s to fingerprint it", path)
	}
	defer f.Close()
	out, err := OfReader(f)
	if err != nil {
		return "", errs.Wrap(errs.CodeIO, err, "fingerprint %s", path)
	}
	return out, nil
}

// Fit reports whether a string looks like a fingerprint this tool wrote.
func Fit(s string) bool {
	if len(s) != Width {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// Short cuts a fingerprint down for a narrow column.
func Short(s string, width int) string {
	if width <= 0 || width >= len(s) {
		return s
	}
	return s[:width]
}

// OfAll fingerprints a whole set of named contents, so a caller can build a
// snapshot without touching a disk.
func OfAll(contents map[string]string) map[string]string {
	out := make(map[string]string, len(contents))
	for name, text := range contents {
		out[name] = OfString(text)
	}
	return out
}

// Shared lists the fingerprints that more than one name carries, the most shared
// first, then by fingerprint.
func Shared(fingerprints map[string]string) []string {
	byPrint := map[string][]string{}
	for name, print := range fingerprints {
		byPrint[print] = append(byPrint[print], name)
	}
	out := make([]string, 0, len(byPrint))
	for print, names := range byPrint {
		if len(names) > 1 {
			out = append(out, print)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if len(byPrint[out[i]]) != len(byPrint[out[j]]) {
			return len(byPrint[out[i]]) > len(byPrint[out[j]])
		}
		return out[i] < out[j]
	})
	return out
}

// Sum folds a whole list of fingerprints into one, so two snapshots can be
// compared with a single string.
func Sum(prints []string) string {
	ordered := make([]string, len(prints))
	copy(ordered, prints)
	sort.Strings(ordered)
	return OfString(strings.Join(ordered, "\n"))
}
