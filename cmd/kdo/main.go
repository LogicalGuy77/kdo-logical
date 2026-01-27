// Package main provides the entry point for the KodeOps CLI.
//
// # Startup Time Optimization (12-Factor App - Factor IX: Disposability)
//
// The CLI is optimized for fast startup (< 1 second) through lazy initialization:
//
//   - Docker client: Created only when a command actually needs it (in RunE functions)
//   - Configuration: Loaded via cobra.OnInitialize, only when a command executes
//   - Backing services: Connected on-demand, not at startup
//   - No global state: Each command creates fresh instances
//
// This ensures the CLI starts quickly and behaves well in containerized environments.
package main

func main() {
	Execute()
}
