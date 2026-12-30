package enrich

import (
	"os"
	"testing"

	"hamtex/db"
)

func TestMain(m *testing.M) {
	db.SuffixTestDatabase("enrich")
	os.Exit(m.Run())
}
