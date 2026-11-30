package env_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/viardex/viardex-go-libs/env"
)

type sampleConfig struct {
	Port int    `env:"TEST_PORT" envDefault:"8080"`
	Host string `env:"TEST_HOST" envDefault:"localhost"`
}

func TestLoad_Defaults(t *testing.T) {
	cfg, err := env.Load[sampleConfig]()
	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, "localhost", cfg.Host)
}

func TestGetEnvHelpers(t *testing.T) {
	t.Setenv("TEST_STRING", "viardex")
	t.Setenv("TEST_INT", "42")
	t.Setenv("TEST_BOOL", "true")
	t.Setenv("TEST_DURATION", "5s")
	t.Setenv("TEST_SLICE", "apple, banana, orange")

	assert.Equal(t, "viardex", env.GetEnv("TEST_STRING", "default"))
	assert.Equal(t, "fallback", env.GetEnv("NON_EXISTENT", "fallback"))

	assert.Equal(t, 42, env.GetEnvInt("TEST_INT", 0))
	assert.Equal(t, 100, env.GetEnvInt("NON_EXISTENT_INT", 100))

	assert.True(t, env.GetEnvBool("TEST_BOOL", false))
	assert.False(t, env.GetEnvBool("NON_EXISTENT_BOOL", false))

	assert.Equal(t, 5*time.Second, env.GetEnvDuration("TEST_DURATION", time.Second))
	assert.Equal(t, time.Minute, env.GetEnvDuration("NON_EXISTENT_DUR", time.Minute))

	slice := env.GetEnvSlice("TEST_SLICE", nil, ",")
	assert.Equal(t, []string{"apple", "banana", "orange"}, slice)
	assert.Equal(t, []string{"default"}, env.GetEnvSlice("NON_EXISTENT_SLICE", []string{"default"}, ","))
}

func TestLoadDotEnv_GracefulWhenMissing(t *testing.T) {
	err := env.LoadDotEnv("non_existent_file.env")
	assert.NoError(t, err)
}
