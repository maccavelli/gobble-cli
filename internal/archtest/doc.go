// Package archtest enforces the module import boundaries.
// Stability: internal
//
// The test runs go list -e -deps -test -json ./... and checks thirteen
// rules: rules 1 to 9 are 0004-MADR's import rules, as amended; rule 10
// keeps jsonx a leaf, and rule 11 allows a []byte field with a json tag
// only where listed (0039-MADR D24); rule 12 keeps the nested module
// acpext to the ACP edge (0042-MADR D4); rule 13 keeps internal/config off
// subagent and internal/modelmatch on the standard library alone
// (0076-MADR R321).
// docs/architecture.md lists them.
package archtest
