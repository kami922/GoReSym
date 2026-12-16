# Fuzzing proof of concept on GoReSym (16 December 2026)

Local experiment for the OSS-CRS LFX application (Winter 2027). Not part of
upstream GoReSym, which is archived. Everything here lives on the local branch
`fuzz-poc`; `master` is untouched.

## Why

The OSS-CRS listing asks for fuzzing experience. I wrote a native Go fuzz test
for `parseRtypeGeneric` (objfile/layouts.go), a decoder I added in PR #78, to
check how it handles malformed input.

`ParseType_impl` (objfile/objfile.go) passes it whatever `read_memory` returns.
`read_memory` returns fewer bytes than requested when the type address is near
the end of a segment (ELF, PE and Mach-O all do this), and nothing above
`ParseType` recovers from a panic. So a malformed or crafted binary could crash
GoReSym instead of getting an error.

## What I changed (branch `fuzz-poc`)

| File | Change |
|---|---|
| `objfile/fuzz_rtype_test.go` | New. `FuzzParseRtypeGeneric`: fuzzes the raw bytes, one runtime version per layout family (1.5, 1.6, 1.7, 1.14, 1.20), 32/64-bit and endianness. Passes if the decoder never panics. |
| `objfile/testdata/fuzz/FuzzParseRtypeGeneric/cbfb876fbc6a2f0f` | New. The crashing input the fuzzer saved. It now runs as a regression test on every `go test`. |
| `objfile/layouts.go` | Fix in `parseRtypeGeneric`: after the layout lookup, return an error if `len(rawData)` is less than `BaseSize64` / `BaseSize32`. Every field offset in the rtype layout tables lies inside BaseSize, so this one check covers all reads. |
| `FUZZ_POC_NOTES.md` | This file. |

## What the fuzzer found

Before the fix, it failed in under a second:

```
panic: runtime error: index out of range [1] with length 1
  readPointer        objfile/layouts.go:391
  parseRtypeGeneric  objfile/layouts.go:915
```

Crashing input: 1 byte (`"0"`), Go 1.6 layout, 64-bit, little-endian. The first
field, `Size`, is an 8-byte read at offset 0 on a 1-byte slice.

Not yet shown: a real crafted binary that reaches this panic end to end. The
reachability argument above comes from reading the code.

## Results after the fix

- Saved crashing input: passes.
- Existing `go test ./objfile`: passes. `gofmt` and `go vet`: clean.
- 10-minute fuzz run with the fix: PASS. 55,743,966 executions (about 93,000/s),
  no panics. Log: `/home/kami/OS/lfx/oss-crs-work/goresym-fuzz-10m.log`.

## Commands

```bash
# run the saved crashing input (passes with the fix; to see the original panic,
# delete the length check in parseRtypeGeneric first, then put it back)
go test ./objfile -run=FuzzParseRtypeGeneric/cbfb876fbc6a2f0f

# fuzz again
go test ./objfile -run='^$' -fuzz=FuzzParseRtypeGeneric -fuzztime=10m
```

## Status

Committed on `fuzz-poc` and pushed to the fork `kami922/GoReSym` on 16 December
2026 (remote name `fork`). Upstream `mandiant/GoReSym` is archived and read-only,
so nothing was or will be sent there.

## How to remove all of this

Uncommitted changes follow you when you switch branches, so clean them first:

```bash
cd /home/kami/OS/GoReSym
git restore objfile/layouts.go
rm -rf objfile/fuzz_rtype_test.go objfile/testdata/fuzz FUZZ_POC_NOTES.md
git switch master
git branch -D fuzz-poc
```

If the changes were already committed on `fuzz-poc`, the last two commands are
enough. If the branch was pushed, also run `git push fork --delete fuzz-poc`
(or delete it on GitHub).
