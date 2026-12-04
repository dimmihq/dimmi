package emaildns_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/app/integrations/email/dns"
)

/*
providerSpec is a domain set up through a provider's domain API.
*/
func providerSpec() dns.Spec {
	return dns.Spec{Domain: "acme.test", OwnershipToken: "tok"}
}

/*
bounceHost is the return path the provider's records point at.
*/
const bounceHost = "bounce.acme.test"

/*
providerRecords are the records such a provider hands back: three
signing aliases and a return path with its own SPF.
*/
func providerRecords() []dns.Record {
	records := make([]dns.Record, 0, 5)
	for _, token := range []string{"t1", "t2", "t3"} {
		records = append(records, dns.Record{
			Purpose: dns.PurposeDKIM, Type: dns.TypeCNAME, Host: token + "._domainkey.acme.test",
			Value: token + ".dkim.amazonses.com", Required: true, Status: dns.StatusMissing,
		})
	}

	return append(records,
		dns.Record{
			Purpose: dns.PurposeReturnPath, Type: dns.TypeMX, Host: bounceHost, Priority: 10,
			Value: "feedback-smtp.eu-west-1.amazonses.com", Status: dns.StatusMissing,
		},
		dns.Record{
			Purpose: dns.PurposeReturnPathSPF, Type: dns.TypeTXT, Host: bounceHost,
			Value: "v=spf1 include:amazonses.com ~all", Status: dns.StatusMissing,
		},
	)
}

/*
expected returns every record the spec's domain needs, a provider's
records placed after ownership as the actions place them.
*/
func expected(spec dns.Spec) []dns.Record {
	records := dns.Expected(spec)
	if spec.Relay {
		return records
	}

	return slices.Concat(records[:1], providerRecords(), records[1:])
}

/*
relaySpec is a domain set up for a relay that signs with our key.
*/
func relaySpec() dns.Spec {
	return dns.Spec{
		Domain: "acme.test", OwnershipToken: "tok", Relay: true,
		Selector: "dimmi202611", PublicKey: strings.Repeat("K", 400), SPFInclude: "include:spf.relay.test",
	}
}

func TestExpectedRecords(t *testing.T) {
	t.Parallel()

	t.Run("asks every domain for ownership and dmarc", func(t *testing.T) {
		t.Parallel()

		got := dns.Expected(providerSpec())

		require.Len(t, got, 2)
		assert.Equal(t, dns.Record{
			Purpose: dns.PurposeOwnership, Type: dns.TypeTXT, Host: "_dimmi-verification.acme.test",
			Value: "dimmi-verification=tok", Required: true, Status: dns.StatusMissing,
		}, got[0])
		assert.Equal(t, dns.PurposeDMARC, got[1].Purpose)
		assert.False(t, got[1].Required)
	})

	t.Run("asks relay domains for our signing key and the relay's spf include", func(t *testing.T) {
		t.Parallel()

		got := dns.Expected(relaySpec())

		require.Len(t, got, 4)
		assert.Equal(t, "dimmi202611._domainkey.acme.test", got[1].Host)
		assert.Equal(t, "v=DKIM1; k=rsa; p="+strings.Repeat("K", 400), got[1].Value)
		assert.True(t, got[1].Required)
		assert.Equal(t, "v=spf1 include:spf.relay.test ~all", got[2].Value)
		assert.False(t, got[2].Required)
	})

	t.Run("leaves the relay spf out when no include is known", func(t *testing.T) {
		t.Parallel()
		spec := relaySpec()
		spec.SPFInclude = ""

		assert.Len(t, dns.Expected(spec), 3)
	})
}

func TestMergeSPF(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name, existing, want string
	}{
		{"starts a record when there is none", "", "v=spf1 include:x.test ~all"},
		{
			"adds the include before a soft fail", "v=spf1 include:_spf.google.com ~all",
			"v=spf1 include:_spf.google.com include:x.test ~all",
		},
		{"adds the include before a hard fail", "v=spf1 mx -all", "v=spf1 mx include:x.test -all"},
		{"keeps a record that already includes it", "v=spf1 INCLUDE:x.test ~all", "v=spf1 INCLUDE:x.test ~all"},
		{"appends to a record without an all", "v=spf1 mx", "v=spf1 mx include:x.test"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, c.want, dns.MergeSPF(c.existing, "include:x.test"))
		})
	}
}

func TestZoneFile(t *testing.T) {
	t.Parallel()

	t.Run("splits long text into strings of 255 bytes", func(t *testing.T) {
		t.Parallel()

		chunks := dns.TXTChunks(strings.Repeat("a", 600))

		require.Len(t, chunks, 3)
		assert.Len(t, chunks[0], 255)
		assert.Len(t, chunks[2], 90)
		assert.Equal(t, []string{"short"}, dns.TXTChunks("short"))
	})

	t.Run("writes every record with a value as a zone file line", func(t *testing.T) {
		t.Parallel()
		records := expected(providerSpec())
		records = append(records, dns.Expected(relaySpec())[1], dns.Record{Type: dns.TypeTXT, Host: "x.acme.test"})

		got := dns.BIND(records)

		assert.Contains(t, got, "_dimmi-verification.acme.test. 3600 IN TXT \"dimmi-verification=tok\"\n")
		assert.Contains(t, got, "t1._domainkey.acme.test. 3600 IN CNAME t1.dkim.amazonses.com.\n")
		assert.Contains(t, got, "bounce.acme.test. 3600 IN MX 10 feedback-smtp.eu-west-1.amazonses.com.\n")
		assert.Contains(t, got, `IN TXT "v=DKIM1; k=rsa; p=`+strings.Repeat("K", 237)+`" "`)
		assert.NotContains(t, got, "x.acme.test")
	})
}
