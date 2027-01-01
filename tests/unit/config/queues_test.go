package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	frameworkconfig "github.com/dimmihq/dimmi/framework/config"
	"github.com/dimmihq/dimmi/framework/foundation"

	"github.com/dimmihq/dimmi/app"
	aijobs "github.com/dimmihq/dimmi/app/ai/jobs"
)

func TestQueues(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "videos", aijobs.MakeArticleVideoArgs{}.Options().Queue)

	for name, tc := range map[string]struct {
		environ []string
		want    map[string]int
	}{
		"gives videos a queue of their own": {
			want: map[string]int{"default": 10, "videos": 10},
		},
		"makes as many videos at once as it is told": {
			environ: []string{"DIMMI_QUEUE__QUEUES__DEFAULT=10", "DIMMI_QUEUE__QUEUES__VIDEOS=1000"},
			want:    map[string]int{"default": 10, "videos": 1000},
		},
		"still makes videos when only the default queue is set": {
			environ: []string{"DIMMI_QUEUE__QUEUES__DEFAULT=20"},
			want:    map[string]int{"default": 20, "videos": 10},
		},
		"leaves a node that is meant for other queues alone": {
			environ: []string{"DIMMI_QUEUE__QUEUES__VIDEOS=50"},
			want:    map[string]int{"videos": 50},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var cfg foundation.Config

			require.NoError(t, frameworkconfig.LoadInto(t.Context(), frameworkconfig.LoadOptions{
				Name: "dimmi-test", EnvPrefix: "DIMMI", Environ: tc.environ,
			}, &cfg))

			app.New("test").ConfigureFramework(&cfg)
			assert.Equal(t, tc.want, cfg.Queue.Queues)
		})
	}
}
