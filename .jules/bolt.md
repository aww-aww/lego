## 2026-02-17 - Compiled Regex Performance
**Learning:** Pre-compiling `regexp.MustCompile` to a package-level variable in Go yielded a ~40% performance improvement (15769 ns/op -> 9529 ns/op) for the `getLinks` function.
**Action:** Always check for `regexp.MustCompile` inside hot paths and move them to package level variables.
