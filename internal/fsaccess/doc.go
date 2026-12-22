// Package fsaccess names the path, the cause and the fix when gobble cannot
// use one of its own files (0092-MADR D1). Explain wraps a file-access error
// with the path, what gobble was doing, the cause in words and, for a
// permission or ownership cause, the command that repairs it; Reporter shows
// each path's fault once per run (0092-MADR X6).
// Stability: internal
package fsaccess
