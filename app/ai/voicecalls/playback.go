/*
|--------------------------------------------------------------------------
| What The Visitor Hears
|--------------------------------------------------------------------------
|
| The voice makes sound faster than it plays, so a call keeps count of
| how long the browser still plays. A cough or a slammed door stops the
| voice like a question does. When nobody turns out to have spoken, the
| answer it cut off is said again, once.
|
*/

package voicecalls

import (
	"time"

	"github.com/dimmihq/dimmi/app/contracts"
)

/*
bytesPerSecond is a second of a call's sound.
*/
const bytesPerSecond = contracts.VoiceSampleRate * 2

/*
playback is what the visitor hears: the answer being said, when its sound
ends, and the answer that was cut off.
*/
type playback struct {
	answer string
	until  time.Time
	cut    string
}

/*
answers starts an answer that is said again when a noise cuts it off, or
none for an empty text.
*/
func (l *live) answers(text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.playback.answer, l.playback.cut = text, ""
}

/*
plays counts sound the browser was sent.
*/
func (l *live) plays(pcm []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	from := l.calls.Clock.Now()
	if l.playback.until.After(from) {
		from = l.playback.until
	}
	l.playback.until = from.Add(time.Duration(len(pcm)) * time.Second / bytesPerSecond)
}

/*
cutOff notes the answer the visitor did not hear to its end.
*/
func (l *live) cutOff() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.calls.Clock.Now()
	if l.playback.until.After(now) {
		l.playback.cut, l.playback.until = l.playback.answer, now
	}
}

/*
unheard takes the answer that was cut off, empty when none was.
*/
func (l *live) unheard() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := l.playback.cut
	if cut != "" {
		l.playback.answer, l.playback.cut = "", ""
	}
	return cut
}
