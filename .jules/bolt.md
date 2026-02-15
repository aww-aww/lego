## 2026-02-15 - [Regex Compilation Overhead]
**Learning:** `regexp.MustCompile` is surprisingly expensive in Go (parsing and compiling to a state machine). In hot paths like HTTP header parsing (`getLink`), this can cause significant allocation churn (53 allocs/op -> 6 allocs/op).
**Action:** Always look for `regexp.MustCompile` inside functions that are called frequently. Move them to package-level variables.
