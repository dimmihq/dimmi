/*
|--------------------------------------------------------------------------
| Call Settings
|--------------------------------------------------------------------------
|
| Voice calls start off, and an admin turns them on and picks how they
| sound. Whether a workspace may offer them at all is decided with the
| calls themselves.
|
*/

package widget

import (
	"slices"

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
func applyCalls(p *models.SaveWidgetSettingsParams, c SettingsChange) error {
	if c.CallsVoice != nil {
		if !slices.Contains(VoiceStyles(), contracts.VoiceStyle(*c.CallsVoice)) {
			return exceptions.WidgetField("calls_voice", "Pick warm, bright, calm or deep.")
		}
		p.CallsVoice = c.CallsVoice
	}

	set(&p.CallsEnabled, c.CallsEnabled)

	return nil
}
