// Package project holds the Project aggregate and the rules that decide when a
// repo, a workload and an image are the same thing.
package project

// ID identifies a Project. Matching rules that assign one arrive in Phase 1.
type ID string
