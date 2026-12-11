package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRetentionIntervalSpec_KeepCount(t *testing.T) {
	intervals, err := ParseRetentionIntervalSpec("1x1h(keep=all) | 2x1d(keep=3) | 1x1w")
	require.NoError(t, err)
	require.Len(t, intervals, 4)
	assert.Equal(t, RetentionGridKeepCountAll, intervals[0].KeepCount())
	assert.Equal(t, time.Hour, intervals[0].Length())
	assert.Equal(t, 3, intervals[1].KeepCount())
	assert.Equal(t, 3, intervals[2].KeepCount())
	assert.Equal(t, 1, intervals[3].KeepCount())

	for _, spec := range []string{
		"1x1h(keep=0)",
		"1x1h(keep=-1)",
		"1x1h(keep=-2)",
		"1x1h(keep=all) | 24x1h(keep=0)",
	} {
		t.Run(spec, func(t *testing.T) {
			_, err := ParseRetentionIntervalSpec(spec)
			assert.Error(t, err)
		})
	}
}
