package main

import (
	"os"
	"testing"

	"hamtex/db"
)

func TestMain(m *testing.M) {
	// Own database per package (#80), as in db, agent, server, evidence, guard,
	// enrich, intercept, llmrec and cmd/hamtex-mcp-server, so parallel go test
	// runs do not contend on the shared base database.
	db.SuffixTestDatabase("cmd_hamtex")
	os.Exit(m.Run())
}
