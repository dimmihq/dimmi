/*
|--------------------------------------------------------------------------
| Knowledge Index
|--------------------------------------------------------------------------
|
| Semantic search's wiring: the embeddings manager with the install's
| built-in embedder, the workspace vector index, the article hook that
| keeps chunks in step with publishing, the default binding every new
| workspace gets, the embedding jobs, and the listener that remembers
| each closed conversation.
|
*/

package providers

import (
	"cmp"
	"context"
	"errors"

	"github.com/dimmihq/dimmi/framework/events"
	"github.com/dimmihq/dimmi/framework/queue"

	"github.com/dimmihq/dimmi/app"
	"github.com/dimmihq/dimmi/app/actions/knowledge"
	"github.com/dimmihq/dimmi/app/contracts"
	rerank "github.com/dimmihq/dimmi/app/drivers/rerank/voyage"
	"github.com/dimmihq/dimmi/app/enums"
	appevents "github.com/dimmihq/dimmi/app/events"
	"github.com/dimmihq/dimmi/app/jobs"
	"github.com/dimmihq/dimmi/app/managers"
	"github.com/dimmihq/dimmi/app/support/aikeys"
)

/*
bootKnowledge builds the vector index and hooks it into publishing,
new workspaces and closed conversations.
*/
func bootKnowledge(a *app.App) {
	if a.Embeddings == nil {
		a.Embeddings = managers.NewEmbeddingsManager(managers.EmbeddingsDeps{
			Keys: a.Keys, HTTP: a.HTTP, Config: a.Config.AI, Clock: a.Clock,
		})
	}
	if a.AIKeys == nil {
		a.AIKeys = managers.NewAIKeys(a.DB, a.Keys, a.Config.AI.Managed)
	}
	a.Vectors = &knowledge.Vectors{
		DB: a.DB, Embeddings: a.Embeddings, Cache: a.Cache, Clock: a.Clock, Queue: a.Queue, Config: a.Config.AI,
		Prices: loadPrices(a),
	}
	a.Actions.Articles.Index = a.Vectors
	a.Actions.Translations.Index = a.Vectors
	a.Actions.HelpCenters.Index = a.Vectors
	a.Actions.KnowledgeSettings = &knowledge.Settings{Vectors: a.Vectors}
	a.WorkspaceInitializers.Register(&knowledge.EnsureKnowledgeSettings{Vectors: a.Vectors})
	bootKnowledgeSources(a)

	events.Listen(a.Events, events.AfterCommit, func(ctx context.Context, e appevents.ConversationClosed) error {
		return a.Queue.Push(context.WithoutCancel(ctx), jobs.EmbedConversationArgs{
			WorkspaceID: e.WorkspaceID, ConversationID: e.ConversationID,
		})
	})
}

/*
builtinReranker is the reranker on the built-in embedder's key, or
through OpenRouter when that is the key the install has; nil
when the install configured no key or turned reranking off.
*/
func builtinReranker(a *app.App) contracts.Reranker {
	e := a.Config.AI.Managed.Embeddings
	if e.RerankModel == "" {
		return nil
	}
	if up := a.Config.AI.Managed.OpenRouter; e.APIKey == "" && up.APIKey != "" {
		return rerank.New(rerank.Options{
			BaseURL: cmp.Or(up.BaseURL, aikeys.BaseURLOf(enums.AIProviderOpenRouter)), APIKey: up.APIKey,
			Model: "mongodb/" + e.RerankModel, HTTP: a.HTTP, Clock: a.Clock,
		})
	}
	if e.APIKey == "" {
		return nil
	}
	return rerank.New(rerank.Options{
		BaseURL: e.BaseURL, APIKey: e.APIKey, Model: e.RerankModel, HTTP: a.HTTP, Clock: a.Clock,
	})
}

/*
registerKnowledgeJobs registers the embedding workers.
*/
func registerKnowledgeJobs(a *app.App) error {
	return errors.Join(
		queue.Register(a.Queue, &knowledge.EmbedKnowledgeChunks{Vectors: a.Vectors}),
		queue.Register(a.Queue, &knowledge.ReembedWorkspaceKnowledge{Vectors: a.Vectors}),
		queue.Register(a.Queue, &knowledge.SweepKnowledgeEmbeddings{Vectors: a.Vectors}),
		queue.Register(a.Queue, &knowledge.EmbedConversation{Vectors: a.Vectors}),
		registerKnowledgeSourceJobs(a),
	)
}
