package browser

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

/*
TestGuard is what a session may ask of a product: everything while it
signs in, and nothing that changes the product afterwards.
*/
func TestGuard(t *testing.T) {
	t.Parallel()

	const address = "https://app.example.com/graphql"

	post := func(body string) request { return request{URL: address, Method: "POST", Body: body} }
	cases := map[string]struct {
		request         request
		looking, saving bool
	}{
		"reading a page":          {request{URL: "https://app.example.com/board", Method: "GET"}, true, true},
		"a font":                  {request{URL: "https://fonts.gstatic.com/a.woff2", Method: "GET"}, true, true},
		"a search":                {request{URL: "https://app.example.com/search", Method: "POST"}, true, true},
		"editing":                 {request{URL: "https://app.example.com/items/1", Method: "PATCH"}, false, true},
		"deleting":                {request{URL: "https://app.example.com/items/1", Method: "DELETE"}, false, false},
		"paying":                  {request{URL: "https://app.example.com/billing/pay", Method: "PUT"}, false, false},
		"a GraphQL query":         {post(`{"query":"query Items { items }"}`), true, true},
		"a GraphQL change":        {post(`{"query":"\n mutation CreateItem { x }"}`), false, true},
		"a change without a name": {post(`{"query":"mutation { deleteItem }"}`), false, false},
		"an invitation":           {post(`{"query":"mutation SendInvitations { x }"}`), false, false},
		"renewing the session":    {post(`{"query":"mutation RenewToken { x }"}`), true, true},
		"a change among queries":  {post(`[{"query":"query A { a }"},{"query":"mutation B { b }"}]`), false, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			looking, saving := newGuard([]string{"app.example.com"}), newGuard([]string{"app.example.com"})
			looking.readOnly, saving.careful = true, true
			assert.Equal(t, c.looking, looking.allows(c.request), "while only looking")
			assert.Equal(t, c.saving, saving.allows(c.request), "while allowed to save")
			assert.Equal(t, !c.looking, len(looking.takeRefused()) > 0)
		})
	}

	assert.False(t, newGuard([]string{"app.example.com"}).allows(request{URL: "https://other.example.net/", Method: "GET"}))
}
