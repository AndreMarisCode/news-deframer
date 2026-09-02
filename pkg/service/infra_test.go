package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildInfo(t *testing.T) {
	result, err := NewInfra().BuildInfo(context.Background())

	require.NoError(t, err)
	require.Equal(t, "github.com/AndreMarisCode/news-deframer", result)
}
