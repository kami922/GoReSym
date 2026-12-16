package objfile

import "testing"

// One runtime version per rtype layout family known to getRtypeLayout.
var fuzzRtypeVersions = []string{"1.5", "1.6", "1.7", "1.14", "1.20"}

// FuzzParseRtypeGeneric checks that parseRtypeGeneric never panics.
//
// In GoReSym the bytes come from read_memory, which returns fewer bytes than
// requested when a type address lies near the end of a segment. So the
// decoder can receive a slice of any length, and a malformed binary must give
// an error, not a panic.
func FuzzParseRtypeGeneric(f *testing.F) {
	// Seed: a zeroed buffer large enough for every layout (Go 1.5, 64-bit, is 72 bytes).
	f.Add(make([]byte, 72), uint8(4), true, true)

	f.Fuzz(func(t *testing.T, data []byte, v uint8, is64bit, littleendian bool) {
		version := fuzzRtypeVersions[int(v)%len(fuzzRtypeVersions)]
		parseRtypeGeneric(data, version, is64bit, littleendian)
	})
}
