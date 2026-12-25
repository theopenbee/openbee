package bee

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ai "github.com/theopenbee/openbee/internal/ai"
	"github.com/theopenbee/openbee/internal/ai/aitest"
	"github.com/theopenbee/openbee/internal/domain/enginecfg"
	"github.com/theopenbee/openbee/internal/domain/env"
	"github.com/theopenbee/openbee/internal/infra/config"
	"github.com/theopenbee/openbee/internal/infra/model"
	"github.com/theopenbee/openbee/internal/infra/store"
)

type mapSystemConfigs map[string]string

func (m mapSystemConfigs) Get(_ context.Context, key string) (model.SystemConfig, bool, error) {
	value, ok := m[key]
	return model.SystemConfig{Key: key, Value: value}, ok, nil
}

func TestBeeProcessResolveModel(t *testing.T) {
	configs := mapSystemConfigs{
		"engine_models_global":               `{"pi":"deepseek/deepseek-flash","claude":"sonnet"}`,
		model.SystemConfigKeyEngineModelsBee: `{"claude":"opus"}`,
	}
	cases := []struct{ engine, want string }{
		{"claude", "opus"},
		{"pi", ""},
		{"codex", ""},
	}
	for _, tc := range cases {
		p := &BeeProcess{sysConfigStore: configs, engineCfg: enginecfg.NewStore(tc.engine, "", aitest.IDs("claude", "pi", "codex"))}
		assert.Equal(t, tc.want, p.resolveModel(context.Background()), tc.engine)
	}

	bare := &BeeProcess{engineCfg: enginecfg.NewStore("claude", "", aitest.IDs("claude"))}
	assert.Equal(t, "", bare.resolveModel(context.Background()))
}

func TestBeeProcessResolveEffort(t *testing.T) {
	configs := mapSystemConfigs{
		"engine_efforts_global":               `{"pi":"medium","claude":"high"}`,
		model.SystemConfigKeyEngineEffortsBee: `{"claude":" max "}`,
	}
	cases := []struct{ engine, want string }{
		{"claude", "max"},
		{"pi", ""},
		{"codex", ""},
	}
	for _, tc := range cases {
		p := &BeeProcess{sysConfigStore: configs, engineCfg: enginecfg.NewStore(tc.engine, "", aitest.IDs("claude", "pi", "codex"))}
		assert.Equal(t, tc.want, p.resolveEffort(context.Background()), tc.engine)
	}

	bare := &BeeProcess{engineCfg: enginecfg.NewStore("claude", "", aitest.IDs("claude"))}
	assert.Equal(t, "", bare.resolveEffort(context.Background()))
}

func TestBeeProcessResolveEngineArgs(t *testing.T) {
	configs := mapSystemConfigs{
		"engine_args_global":               `{"claude":"--verbose","pi":"--no-tools"}`,
		model.SystemConfigKeyEngineArgsBee: `{"claude":"--debug 'a b'"}`,
	}
	cases := []struct {
		engine string
		want   []string
	}{
		{"claude", []string{"--debug", "a b"}},
		{"pi", nil},
	}
	for _, tc := range cases {
		p := &BeeProcess{sysConfigStore: configs, engineCfg: enginecfg.NewStore(tc.engine, "", aitest.IDs("claude", "pi"))}
		assert.Equal(t, tc.want, p.resolveEngineArgs(context.Background()), tc.engine)
	}

	bare := &BeeProcess{engineCfg: enginecfg.NewStore("claude", "", aitest.IDs("claude"))}
	assert.Nil(t, bare.resolveEngineArgs(context.Background()))
}

func TestBeeProcessRunPassesModelAndEffort(t *testing.T) {
	db, err := store.InitDB(t.TempDir() + "/test.db")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	envs, err := env.NewService(store.NewEnvConfigStore(db), "0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20")
	require.NoError(t, err)
	engine := &aitest.Engine{}
	configs := mapSystemConfigs{
		model.SystemConfigKeyEngineArgsBee:    `{"claude":"--verbose"}`,
		model.SystemConfigKeyEngineModelsBee:  `{"claude":"opus"}`,
		model.SystemConfigKeyEngineEffortsBee: `{"claude":"medium"}`,
		"engine_args_global":                  `{"claude":"--debug"}`,
	}
	cfg := config.BeeConfig{RPC: config.RPCConfig{TokenSecret: "secret"}}
	p := NewBeeProcess(cfg, engine, envs, configs, enginecfg.NewStore("claude", "", aitest.IDs("claude")))

	_, err = p.Run(context.Background(), t.TempDir(), "hi", ai.RunOptions{ExecutionID: "exec-1", Effort: "ignored"}, "")
	require.NoError(t, err)

	runs := engine.Runs()
	require.Len(t, runs, 1)
	assert.Equal(t, []string{"--verbose"}, runs[0].ExtraArgs)
	assert.Equal(t, "opus", runs[0].Model)
	assert.Equal(t, "medium", runs[0].Effort)
}
