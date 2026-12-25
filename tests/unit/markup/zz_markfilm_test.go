package markup_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/dimmihq/dimmi/framework/clock"
	"github.com/dimmihq/dimmi/framework/httpclient"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/support/markup"
)

func TestMarkFilm(t *testing.T) {
	client, err := httpclient.New(httpclient.Config{AllowHosts: []string{"localhost:9222", "127.0.0.1:9222", "localhost:13456"}, Timeout: time.Minute, MaxBody: 50 << 20})
	require.NoError(t, err)
	l := &browser.Launcher{HTTP: client, Clock: clock.System(), URL: "http://localhost:9222"}
	ctx := t.Context()
	s, err := l.Open(ctx, browser.Options{Hosts: []string{"localhost"}, Width: 1280, Height: 800, Scale: 2})
	require.NoError(t, err)
	defer s.Close(ctx)
	var text string
	read := func() { v, err := s.Read(ctx, 0); require.NoError(t, err); text = fmt.Sprintf("%+v", v) }
	ref := func(what string) int {
		m := regexp.MustCompile(`\[(\d+)\] ` + what).FindStringSubmatch(text)
		if m == nil {
			t.Fatal("no ", what, text)
		}
		n := 0
		fmt.Sscan(m[1], &n)
		return n
	}
	click := func(what string) { require.NoError(t, s.Click(ctx, ref(what))); read() }
	shoot := func(name string, around []string, mark string) {
		sh := browser.Shot{Marked: []int{ref(mark)}}
		for _, a := range around {
			sh.Around = append(sh.Around, ref(a))
		}
		p, err := s.Capture(ctx, sh)
		require.NoError(t, err)
		b := p.Boxes[sh.Marked[0]]
		out, err := markup.Draw(markup.Drawing{PNG: p.PNG, Scale: p.Scale, Marks: []markup.Mark{{Kind: "box", X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}}})
		require.NoError(t, err)
		e, _ := json.Marshal(map[string]any{"w": p.Width, "h": p.Height, "scale": p.Scale, "elements": p.Elements, "marks": out.Marks})
		require.NoError(t, os.WriteFile("/tmp/live/new/"+name+".json", e, 0o644))
		require.NoError(t, os.WriteFile("/tmp/live/new/"+name+"-clean.png", p.PNG, 0o644))
		require.NoError(t, os.WriteFile("/tmp/live/new/"+name+".png", out.PNG, 0o644))
	}
	require.NoError(t, s.Goto(ctx, "http://localhost:13456/login"))
	read()
	require.NoError(t, s.Type(ctx, ref(`textbox "Username`), "maya"))
	require.NoError(t, s.Type(ctx, ref(`textbox "Password`), "Orbit-Lantern-42"))
	click(`button "LOGIN`)
	time.Sleep(time.Second)
	read()
	require.NoError(t, s.Goto(ctx, "http://localhost:13456/labels"))
	read()
	shoot("labels", nil, `link "NEW LABEL"`)
	click(`link "NEW LABEL"`)
	t.Log(text)
	shoot("form", []string{`dialog "Create`, `button "CREATE"`}, `textbox "Title"`)
}
