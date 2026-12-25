/*
|--------------------------------------------------------------------------
| Call Settings
|--------------------------------------------------------------------------
|
| Voice calls start off. The voice providers do not allow their services
| on sites children are likely to use, nor for medical advice, so an
| admin confirms neither applies before calls turn on. The confirmation
| is kept with its time and asked for once.
|
*/

package widget

import (
	"slices"
	"time"

	"github.com/dimmihq/dimmi/app/contracts"
	"github.com/dimmihq/dimmi/app/exceptions"
	"github.com/dimmihq/dimmi/app/models"
)

/*
VoiceStyles are the styles a workspace may choose for its calls.
*/
func VoiceStyles() []contracts.VoiceStyle {
	return []contracts.VoiceStyle{
		contracts.VoiceStyleWarm, contracts.VoiceStyleBright, contracts.VoiceStyleCalm, contracts.VoiceStyleDeep,
	}
}

/*
CallsVoice is the style the widget's calls speak in, warm until one is
chosen.
*/
func CallsVoice(w models.WidgetSetting) contracts.VoiceStyle {
	if w.CallsVoice == nil {
		return contracts.VoiceStyleWarm
	}

	return contracts.VoiceStyle(*w.CallsVoice)
}

/*
applyCalls copies the call settings.
*/
func applyCalls(p *models.SaveWidgetSettingsParams, c SettingsChange, now time.Time) error {
	if c.CallsConfirmed != nil && !*c.CallsConfirmed {
		p.CallsConfirmedAt = nil
	} else if c.CallsConfirmed != nil && p.CallsConfirmedAt == nil {
		p.CallsConfirmedAt = &now
	}

	if c.CallsVoice != nil {
		if !slices.Contains(VoiceStyles(), contracts.VoiceStyle(*c.CallsVoice)) {
			return exceptions.WidgetField("calls_voice", "Pick warm, bright, calm or deep.")
		}
		p.CallsVoice = c.CallsVoice
	}

	set(&p.CallsEnabled, c.CallsEnabled)
	if p.CallsEnabled && p.CallsConfirmedAt == nil {
		return exceptions.WidgetField("calls_confirmed",
			"Confirm the site is not meant for children and gives no medical advice.")
	}

	return nil
}
