/*
|--------------------------------------------------------------------------
| AI Feature
|--------------------------------------------------------------------------
|
| A feature is one kind of work dimmi asks a model for. A provider
| serves some of them and not others, so a feature is what a key turns
| on: an OpenRouter key turns on all of them, a key of one company only
| the ones that company has models for.
|
*/

package enums

/*
AIFeature names one kind of work a model does for dimmi.
*/
type AIFeature string

/*
The features, in the order the settings show them: writing answers,
searching the knowledge by meaning, making and editing pictures, reading
a script aloud, composing music, making video clips and talking live on
a call.
*/
const (
	AIFeatureAnswers AIFeature = "answers"
	AIFeatureSearch  AIFeature = "search"
	AIFeatureImages  AIFeature = "images"
	AIFeatureVoice   AIFeature = "voice"
	AIFeatureMusic   AIFeature = "music"
	AIFeatureVideo   AIFeature = "video"
	AIFeatureCalls   AIFeature = "calls"
)

/*
AIFeatures returns every feature, in display order.
*/
func AIFeatures() []AIFeature {
	return []AIFeature{
		AIFeatureAnswers, AIFeatureSearch, AIFeatureImages, AIFeatureVoice,
		AIFeatureMusic, AIFeatureVideo, AIFeatureCalls,
	}
}
