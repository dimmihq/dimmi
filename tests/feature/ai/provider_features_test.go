package ai_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fhttp "github.com/dimmihq/dimmi/framework/http"
	"github.com/dimmihq/dimmi/framework/httpclient/httpclienttest"
	"github.com/dimmihq/dimmi/framework/testkit"

	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/managers"
	"github.com/dimmihq/dimmi/tests"
)

const (
	routerKeyEnv = "DIMMI_AI__MANAGED__OPENROUTER__API_KEY=sk-or-managed"
	googleKeyEnv = "DIMMI_AI__MANAGED__GOOGLE__API_KEY=g-managed"
	metaKeyEnv   = "DIMMI_AI__MANAGED__META__API_KEY=m-managed"
	openAIKeyEnv = "DIMMI_AI__MANAGED__OPENAI__API_KEY=sk-managed"

	routerCompletions = "POST https://openrouter.ai/api/v1/chat/completions"
	openAICompletions = "POST https://api.openai.com/v1/chat/completions"
	fishBalance       = "GET https://api.fish.audio/wallet/self/api-credit"
)

/*
stubProviders answers the key checks of every provider these tests
connect.
*/
func stubProviders(d tests.Desk) {
	f := httpclienttest.New(d.TC.App.HTTP).PreventStrayRequests()
	f.Stub("GET https://openrouter.ai/api/v1/key", jsonReply(fhttp.StatusOK, `{"data":{"label":"sk-or"}}`))
	f.Stub("GET https://openrouter.ai/api/v1/models*", jsonReply(fhttp.StatusOK,
		`{"data":[{"id":"openai/gpt-6-luna"},{"id":"google/gemini-3.8-flash"}]}`))
	f.Stub("GET https://api.meta.ai/v1/models*", jsonReply(fhttp.StatusOK,
		`{"object":"list","data":[{"id":"muse-ember-1.1","object":"model"},{"id":"muse-video-2.0","object":"model"}]}`))
	f.Stub("GET https://api.openai.com/v1/models*", jsonReply(fhttp.StatusOK,
		`{"object":"list","data":[{"id":"gpt-6-luna","object":"model"}]}`))
	f.Stub(fishBalance, jsonReply(fhttp.StatusOK, `{"credit":"10"}`))
}

/*
connect adds a connection through the API and returns its public id.
*/
func connect(t *testing.T, d tests.Desk, provider string) string {
	t.Helper()
	return d.Owner.PostJSON("/api/v1/ai/keys", testkit.JSON{
		"name": provider, "provider": provider, "api_key": "key-for-" + provider,
	}).AssertCreated().AssertJSONPath("data.status", "valid").String("data.id")
}

/*
coverageOf reads which features work and on which connection.
*/
func coverageOf(t *testing.T, d tests.Desk) map[string]string {
	t.Helper()
	res := d.Owner.GetJSON(agentPath(t, d)).AssertOK()
	var body struct {
		Data struct {
			Coverage []struct {
				Feature string  `json:"feature"`
				On      bool    `json:"on"`
				KeyID   *string `json:"key_id"`
			} `json:"coverage"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(res.Body, &body))
	out := map[string]string{}
	for _, c := range body.Data.Coverage {
		switch {
		case !c.On:
			out[c.Feature] = "off"
		case c.KeyID == nil:
			out[c.Feature] = "built in"
		default:
			out[c.Feature] = *c.KeyID
		}
	}
	return out
}

func TestProviderFeatures(t *testing.T) {
	t.Parallel()

	t.Run("one openrouter key turns on everything but live calls", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		stubProviders(d)
		d.TC.App.AIKeys.Offer(enums.AIFeatures()...)
		for feature, state := range coverageOf(t, d) {
			assert.Equal(t, "off", state, feature)
		}

		id := connect(t, d, "openrouter")

		got := coverageOf(t, d)
		assert.Len(t, got, len(enums.AIFeatures()))
		for feature, key := range got {
			if feature == string(enums.AIFeatureCalls) {
				assert.Equal(t, "off", key)
				continue
			}
			assert.Equal(t, id, key, feature)
		}
		for _, feature := range enums.AIFeatures()[2:] {
			if feature == enums.AIFeatureCalls {
				continue
			}
			access, err := d.TC.App.AIKeys.For(t.Context(), d.TC.Workspace.Workspace.ID, feature)
			require.NoError(t, err)
			assert.Equal(t, enums.AIProviderOpenRouter, access.Provider)
			assert.Equal(t, "key-for-openrouter", access.APIKey)
			assert.True(t, access.Own())
			assert.NotEmpty(t, access.Model)
		}
	})

	t.Run("a company's key turns on only what it sells", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		stubProviders(d)
		d.TC.App.AIKeys.Offer(enums.AIFeatures()...)

		id := connect(t, d, "meta")

		assert.Equal(t, map[string]string{
			"answers": id, "search": "off", "images": id, "voice": "off", "music": "off", "video": id, "calls": "off",
		}, coverageOf(t, d))
		_, err := d.TC.App.AIKeys.For(t.Context(), d.TC.Workspace.Workspace.ID, enums.AIFeatureVoice)
		assert.ErrorIs(t, err, managers.ErrNoAIKey)
	})

	t.Run("asks the maker of a model before openrouter", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		stubProviders(d)
		connect(t, d, "openrouter")
		connect(t, d, "meta")

		all, err := d.TC.App.AIKeys.All(t.Context(), d.TC.Workspace.Workspace.ID, enums.AIFeatureVideo)

		require.NoError(t, err)
		require.Len(t, all, 2)
		assert.Equal(t, "meta:muse-video-2.0", all[0].String())
		assert.Equal(t, "openrouter:meta/muse-video-2", all[1].String())
	})

	t.Run("uses the install's keys after the workspace's own", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t, tests.WithEnv(metaKeyEnv, routerKeyEnv))
		stubProviders(d)
		connect(t, d, "openrouter")

		all, err := d.TC.App.AIKeys.All(t.Context(), d.TC.Workspace.Workspace.ID, enums.AIFeatureImages)

		require.NoError(t, err)
		require.Len(t, all, 3)
		assert.True(t, all[0].Own())
		assert.Equal(t, enums.AIProviderMeta, all[1].Provider)
		assert.False(t, all[1].Own())
		assert.Equal(t, enums.AIProviderOpenRouter, all[2].Provider)
	})

	t.Run("never does on the install's keys what needs a workspace's own", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t, tests.WithEnv(metaKeyEnv, routerKeyEnv))
		stubProviders(d)
		d.TC.App.AIKeys.RequireOwn(enums.AIFeatureVideo)
		workspace := d.TC.Workspace.Workspace.ID

		_, err := d.TC.App.AIKeys.For(t.Context(), workspace, enums.AIFeatureVideo)
		require.ErrorIs(t, err, managers.ErrNoAIKey)
		d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenters_enabled": true}).AssertStatus(409).
			AssertJSONPath("code", "presenters_need_key")

		connect(t, d, "openrouter")
		all, err := d.TC.App.AIKeys.All(t.Context(), workspace, enums.AIFeatureVideo)
		require.NoError(t, err)
		require.Len(t, all, 1)
		assert.True(t, all[0].Own())
		assert.True(t, all[0].Checked)
		d.Owner.PatchJSON("/api/v1/video-settings", testkit.JSON{"presenters_enabled": true}).AssertOK().
			AssertJSONPath("presenters_enabled", true).AssertJSONPath("presenters_key_ready", true)
	})

	t.Run("lists only providers whose key does something here", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)

		before := string(d.Owner.GetJSON(agentPath(t, d)).AssertOK().Body)
		d.TC.App.AIKeys.Offer(enums.AIFeatureVoice)
		after := string(d.Owner.GetJSON(agentPath(t, d)).AssertOK().Body)

		assert.NotContains(t, before, `"id":"fishaudio"`)
		assert.Contains(t, after, `"id":"fishaudio"`)
	})

	t.Run("no longer offers three providers, and keeps their saved keys working", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		f := httpclienttest.New(d.TC.App.HTTP).PreventStrayRequests()
		f.Stub("GET https://inference.baseten.co/v1/models*", jsonReply(fhttp.StatusOK,
			`{"object":"list","data":[{"id":"zai-org/GLM-5.3-Flash","object":"model"}]}`))
		id := connect(t, d, "baseten")

		body := string(d.Owner.GetJSON(agentPath(t, d)).AssertOK().Body)

		assert.Contains(t, body, `"id":"anthropic"`)
		for _, gone := range []string{"baseten", "subq", "thinkingmachines"} {
			assert.NotContains(t, body, `"id":"`+gone+`"`)
		}
		assert.Equal(t, id, coverageOf(t, d)["answers"])
		d.Owner.PostJSON("/api/v1/ai/keys/"+id+"/test", nil).AssertOK().AssertJSONPath("data.status", "valid")
	})

	t.Run("speaks narration once a workspace brings a key", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		stubProviders(d)
		voices, workspace := d.TC.App.Actions.Videos.Voice, d.TC.Workspace.Workspace.ID
		assert.False(t, voices.Configured(t.Context(), workspace))

		connect(t, d, "openrouter")
		by, err := voices.Access(t.Context(), workspace)

		require.NoError(t, err)
		assert.True(t, by.OpenRouter && by.Own)
		assert.Equal(t, "https://openrouter.ai/api/v1", by.URL)
	})

	t.Run("never lets a voice key write answers", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		stubProviders(d)
		id := connect(t, d, "fishaudio")

		d.Owner.PatchJSON("/api/v1/ai/settings", testkit.JSON{"answer_key_id": id, "answer_model": "gpt-6-luna"}).
			AssertStatus(422).AssertJSONPath("code", "provider_key_cannot_answer")
	})

	t.Run("keeps nothing of a voice key fish audio refuses", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		httpclienttest.New(d.TC.App.HTTP).PreventStrayRequests().
			Stub(fishBalance, jsonReply(fhttp.StatusUnauthorized, `{"message":"Unauthorized"}`))

		d.Owner.PostJSON("/api/v1/ai/keys", testkit.JSON{
			"name": "Fish", "provider": "fishaudio", "api_key": "wrong",
		}).AssertStatus(422).AssertJSONPath("code", "provider_key_invalid")
	})

	t.Run("starts search with the first key that can, and leaves it with the key", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t)
		stubProviders(d)
		d.Owner.GetJSON("/api/v1/knowledge/settings").AssertOK().AssertJSONPath("data.embeddings_status", "none")

		connect(t, d, "meta")
		d.Owner.GetJSON("/api/v1/knowledge/settings").AssertOK().AssertJSONPath("data.embeddings_status", "none")
		id := connect(t, d, "openrouter")
		d.Owner.GetJSON("/api/v1/knowledge/settings").AssertOK().
			AssertJSONPath("data.pending_model", "openrouter:voyage-4-lite@1024")

		d.Owner.Delete("/api/v1/ai/keys/" + id).AssertNoContent()
		d.Owner.GetJSON("/api/v1/knowledge/settings").AssertOK().
			AssertJSONPath("data.embeddings_status", "none").AssertJSONPath("data.pending_model", nil)
	})
}

func TestInstallOnOneKey(t *testing.T) {
	t.Parallel()

	t.Run("an install with only an openrouter key answers and searches through it", func(t *testing.T) {
		t.Parallel()
		d := tests.NewDesk(t, tests.WithEnv(routerKeyEnv))

		got := coverageOf(t, d)
		assert.Equal(t, map[string]string{"answers": "built in", "search": "built in", "calls": "off"}, got)
		assert.Equal(t, "dimmi:voyage-4-lite@1024", d.TC.App.Embeddings.BuiltinModelKey())

		text, hosts, err := askBuiltInModel(t, "gpt-6-luna", func(f *httpclienttest.Fake) {
			f.Stub(routerCompletions, jsonReply(fhttp.StatusOK, openWeightReply("from openrouter")))
		}, routerKeyEnv)
		require.NoError(t, err)
		assert.Equal(t, "from openrouter", text)
		assert.Equal(t, []string{"openrouter.ai"}, hosts)
	})

	t.Run("a company's own key is used before openrouter", func(t *testing.T) {
		t.Parallel()

		text, hosts, err := askBuiltInModel(t, "gpt-6-luna", func(f *httpclienttest.Fake) {
			f.Stub(openAICompletions, jsonReply(fhttp.StatusOK, openWeightReply("from openai")))
		}, routerKeyEnv, openAIKeyEnv)

		require.NoError(t, err)
		assert.Equal(t, "from openai", text)
		assert.NotContains(t, strings.Join(hosts, " "), "openrouter")
	})

	t.Run("a google key on the install offers gemini and nothing else", func(t *testing.T) {
		t.Parallel()
		selfHostOnly(t)
		d := tests.NewDesk(t, tests.WithEnv(googleKeyEnv))

		res := d.Owner.GetJSON(agentPath(t, d)).AssertOK()

		res.AssertJSONPath("data.catalog.dimmi.#", 1)
		res.AssertJSONPath("data.catalog.dimmi.0.id", "gemini-3.8-flash")
	})
}
