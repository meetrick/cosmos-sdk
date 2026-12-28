package cmd_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	cmtcli "github.com/cometbft/cometbft/libs/cli"
	"github.com/stretchr/testify/require"

	"cosmossdk.io/simapp"
	"cosmossdk.io/simapp/simd/cmd"

	"github.com/cosmos/cosmos-sdk/client/flags"
	svrcmd "github.com/cosmos/cosmos-sdk/server/cmd"
	"github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
)

func TestInitCmd(t *testing.T) {
	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs([]string{
		"init",        // Test the init cmd
		"simapp-test", // Moniker
		fmt.Sprintf("--%s=%s", cli.FlagOverwrite, "true"), // Overwrite genesis.json, in case it already exists
	})

	require.NoError(t, svrcmd.Execute(rootCmd, "", simapp.DefaultNodeHome))
}

func TestHomeFlagRegistration(t *testing.T) {
	homeDir := "/tmp/foo"

	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs([]string{
		"query",
		fmt.Sprintf("--%s", flags.FlagHome),
		homeDir,
	})

	require.NoError(t, svrcmd.Execute(rootCmd, "", simapp.DefaultNodeHome))

	result, err := rootCmd.Flags().GetString(flags.FlagHome)
	require.NoError(t, err)
	require.Equal(t, result, homeDir)
}

func TestConfigValidateDoesNotInitializeHome(t *testing.T) {
	home := t.TempDir()
	configDir := filepath.Join(home, "config")
	rootCmd := cmd.NewRootCmd()
	rootCmd.SilenceUsage = true
	cmtcli.PrepareBaseCmd(rootCmd, "SIMD", simapp.DefaultNodeHome)
	rootCmd.SetArgs([]string{"config", "validate", "--home", home})
	require.ErrorContains(t, rootCmd.Execute(), filepath.Join(configDir, "app.toml"))
	require.NoDirExists(t, configDir)

	require.NoError(t, os.Mkdir(configDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(configDir, "app.toml"), []byte("minimum-gas-prices = '0.025stake'\n"), 0o600))
	require.NoError(t, rootCmd.Execute())
	entries, err := os.ReadDir(configDir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.NoDirExists(t, filepath.Join(home, "data"))
}
