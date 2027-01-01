package bandwidthlimit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNoLimitConfig(t *testing.T) {

	conf := NoLimitConfig()

	err := ValidateConfig(conf)
	require.NoError(t, err)

	require.NotPanics(t, func() {
		_ = WrapperFromConfig(conf)
	})
}

func TestZeroMaxIsRejected(t *testing.T) {

	conf := Config{
		Max:            0,
		BucketCapacity: 128 * 1024,
	}

	err := ValidateConfig(conf)
	require.Error(t, err)

	require.PanicsWithError(t, err.Error(), func() {
		_ = WrapperFromConfig(conf)
	})
}
