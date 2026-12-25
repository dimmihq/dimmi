package aiprices

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
TestCostOfCacheWrites is that tokens written to a cache are billed at
their own price, and as fresh input where the model has none.
*/
func TestCostOfCacheWrites(t *testing.T) {
	table := &Table{Models: []ModelPrice{
		{Provider: "a", Match: "exact", Model: "priced", InputPerMtok: "1.00", CacheWritePerMtok: "1.25"},
		{Provider: "a", Match: "exact", Model: "plain", InputPerMtok: "1.00"},
	}}

	assert.Equal(t, int64(1250), *table.Cost("a", "priced", TokenCounts{CacheWrite: 1000}))
	assert.Equal(t, int64(1000), *table.Cost("a", "plain", TokenCounts{CacheWrite: 1000}))
}
