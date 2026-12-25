/*
|--------------------------------------------------------------------------
| Voice Key Check
|--------------------------------------------------------------------------
|
| Fish Audio has voices and no language models, so its key has no model
| driver to be checked through. Asking for the account's credit proves
| the key works and costs nothing.
|
*/

package managers

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/drivers/llm/openai"
	"github.com/dimmihq/dimmi/app/enums"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/aikeys"
)

/*
voiceCheckTimeout bounds the check; a caller's context may end it sooner.
*/
const voiceCheckTimeout = 15 * time.Second

/*
CheckVoiceKey asks Fish Audio whether a connection's key works.
*/
func (m *LLMManager) CheckVoiceKey(ctx context.Context, key models.AiProviderKey) error {
	creds, err := OpenCredentials(ctx, m.keys, key)
	if err != nil {
		return err
	}
	base := strings.TrimSuffix(cmp.Or(str(key.BaseUrl), aikeys.BaseURLOf(enums.AIProviderFishAudio)), "/")
	resp, err := m.httpForKey(key).New().Timeout(voiceCheckTimeout).Accept("application/json").
		WithToken(creds.APIKey).Get(ctx, base+"/wallet/self/api-credit")
	if errors.Is(err, httpclient.ErrBlockedHost) {
		return &contracts.LLMError{Kind: contracts.LLMErrorBlockedHost, Message: "voice host not allowed"}
	}
	if err != nil {
		return &contracts.LLMError{Kind: contracts.LLMErrorNetwork, Message: "voice key check failed"}
	}
	if resp.Status >= 300 {
		return &contracts.LLMError{
			Kind: openai.KindForStatus(resp.Status, ""), HTTPStatus: resp.Status,
			Message: fmt.Sprintf("voice key check answered %d", resp.Status),
		}
	}
	return nil
}
