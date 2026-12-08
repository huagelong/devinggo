package cmd

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/os/gres"
	"github.com/stretchr/testify/require"
)

func TestCommandConfigPrefersExternalFile(t *testing.T) {
	const subprocess = "DEVINGGO_CONFIG_TEST_CHILD"
	const defaultConfig = "manifest/config/config.yaml"
	for _, test := range []struct {
		name string
		flag string
		env  string
		want string
	}{
		{name: "mounted_default", want: "mounted"},
		{name: "relative_flag", flag: defaultConfig, want: "mounted"},
		{name: "explicit_environment", env: "custom.yaml", want: "custom"},
		{name: "flag_over_environment", flag: defaultConfig, env: "custom.yaml", want: "mounted"},
	} {
		t.Run(test.name, func(t *testing.T) {
			// GoFrame's embedded resource registry and one-time command setup are process-wide.
			if os.Getenv(subprocess) != "1" {
				exe, err := os.Executable()
				require.NoError(t, err)
				cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCommandConfigPrefersExternalFile$/^"+test.name+"$")
				cmd.Env = append(os.Environ(), subprocess+"=1")
				output, err := cmd.CombinedOutput()
				require.NoError(t, err, "%s", output)
				return
			}

			t.Chdir(t.TempDir())
			require.NoError(t, os.MkdirAll(filepath.Dir(defaultConfig), 0755))
			require.NoError(t, os.WriteFile(defaultConfig, []byte("acceptance: embedded\n"), 0600))
			data, err := gres.PackWithOption("manifest", gres.Option{})
			require.NoError(t, err)
			require.NoError(t, gres.Add(base64.StdEncoding.EncodeToString(data)))
			require.Contains(t, string(gres.GetContent(defaultConfig)), "acceptance: embedded")

			require.NoError(t, os.WriteFile(defaultConfig, []byte("acceptance: mounted\n"), 0600))
			customConfig, err := filepath.Abs("custom.yaml")
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(customConfig, []byte("acceptance: custom\n"), 0600))
			if test.env != "" {
				t.Setenv("GF_GCFG_FILE", customConfig)
			} else {
				t.Setenv("GF_GCFG_FILE", "")
			}
			t.Setenv("GF_GCFG_PATH", "")

			args := []string{"devinggo"}
			if test.flag != "" {
				args = append(args, "--config", test.flag)
			}
			parser, err := gcmd.ParseArgs(args, map[string]bool{"config": true})
			require.NoError(t, err)
			initCommandConfig(t.Context(), parser)
			require.Equal(t, test.want, g.Cfg().MustGet(t.Context(), "acceptance").String())
		})
	}
}
