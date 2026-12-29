package build_llb

import (
	"context"
	"testing"

	"github.com/moby/buildkit/client/llb"
	specs "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/railwayapp/railpack/core/plan"
	"github.com/stretchr/testify/require"
)

func TestBuildGraphNoCache(t *testing.T) {
	p := &plan.BuildPlan{
		Steps: []plan.Step{
			{
				Name:   "test",
				Caches: []string{"test-cache"},
			},
		},
		Caches: map[string]*plan.Cache{
			"test-cache": {
				Directory: "/root/.cache",
			},
		},
	}

	localState := llb.Local("context")
	cacheStore := NewBuildKitCacheStore("")
	platform := specs.Platform{OS: "linux", Architecture: "amd64"}

	t.Run("with NoCache=false", func(t *testing.T) {
		g, err := NewBuildGraph(p, &localState, cacheStore, "", &platform, "", false)
		require.NoError(t, err)
		require.False(t, g.NoCache)
	})

	t.Run("with NoCache=true", func(t *testing.T) {
		g, err := NewBuildGraph(p, &localState, cacheStore, "", &platform, "", true)
		require.NoError(t, err)
		require.True(t, g.NoCache)
		// NoCache should NOT affect if caches are enabled or not, it just affects the layer cache
		opts, err := g.getCacheMountOptions([]string{"test-cache"})
		require.NoError(t, err)
		require.Len(t, opts, 1)
	})
}

// stepDigests returns the cache digest of the plan's exec commands, keyed by command line.
func stepDigests(t *testing.T, secrets []string) map[string]string {
	t.Helper()
	p := &plan.BuildPlan{
		Secrets: secrets,
		Caches:  map[string]*plan.Cache{},
		Steps: []plan.Step{
			{Name: "packages:mise", Inputs: []plan.Layer{plan.NewImageLayer("debian")}, Commands: []plan.Command{plan.NewExecCommand("mise install")}},
			{Name: "packages:custom", Secrets: []string{"*"}, Inputs: []plan.Layer{plan.NewImageLayer("debian")}, Commands: []plan.Command{plan.NewExecCommand("custom")}},
			{Name: "install", Inputs: []plan.Layer{plan.NewImageLayer("debian")}, Commands: []plan.Command{plan.NewExecCommand("npm ci")}},
		},
	}
	local := llb.Local("context")
	platform := specs.Platform{OS: "linux", Architecture: "amd64"}
	g, err := NewBuildGraph(p, &local, NewBuildKitCacheStore(""), "", &platform, "", false)
	require.NoError(t, err)

	out := map[string]string{}
	for i := range p.Steps {
		step := &p.Steps[i]
		cmd := step.Commands[0].(plan.ExecCommand)
		st, err := g.convertExecCommandToLLB(&StepNode{Step: step, OutputEnv: NewGraphEnvironment()}, cmd, llb.Image("debian"))
		require.NoError(t, err)
		def, err := st.Marshal(context.Background(), llb.LinuxAmd64)
		require.NoError(t, err)
		head, err := def.Head()
		require.NoError(t, err)
		out[cmd.Cmd] = head.String()
	}
	return out
}

func TestAppSecretsDoNotInvalidateToolchainSteps(t *testing.T) {
	before := stepDigests(t, []string{"DATABASE_URL"})
	after := stepDigests(t, []string{"API_KEY", "DATABASE_URL"})
	require.Equal(t, before["mise install"], after["mise install"], "a new app variable must not reinstall the runtime")
	require.NotEqual(t, before["npm ci"], after["npm ci"], "app steps must still get every secret")
	require.NotEqual(t, before["custom"], after["custom"], "a step that asks for secrets must get them")

	for _, name := range []string{"MISE_NODE_MIRROR_URL", "GITHUB_TOKEN"} {
		after := stepDigests(t, []string{name, "DATABASE_URL"})
		require.NotEqual(t, before["mise install"], after["mise install"], "%s must reach mise", name)
	}
}
