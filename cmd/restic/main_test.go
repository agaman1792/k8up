package restic

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"

	"github.com/k8up-io/k8up/v2/cmd"
	"github.com/k8up-io/k8up/v2/restic/cfg"
)

// fakeResticScript answers "snapshots" like an empty repository does and
// records the arguments of the "forget" subcommand.
const fakeResticScript = `#!/bin/sh
case "$1" in
snapshots)
	echo '[]'
	;;
forget)
	echo "$@" > "$0.args"
	;;
esac
`

// The operator passes the keepTags of a retention policy as one comma
// separated value, which the app does not split on its own.
func TestCommand_PruneKeepTags(t *testing.T) {
	tests := map[string]struct {
		keepTags     string
		expectedArgs string
	}{
		"GivenOneTag_ThenKeepTheTag": {
			keepTags:     "keepme",
			expectedArgs: "forget --prune --keep-tag keepme --host=h\n",
		},
		"GivenTwoTags_ThenKeepEachTag": {
			keepTags:     "keepme,other",
			expectedArgs: "forget --prune --keep-tag keepme --keep-tag other --host=h\n",
		},
		"GivenEmptyTags_ThenSkipThem": {
			keepTags:     "keepme, ,",
			expectedArgs: "forget --prune --keep-tag keepme --host=h\n",
		},
		"GivenRepeatedTags_ThenKeepEachTagOnce": {
			keepTags:     "keepme, other,keepme ,other",
			expectedArgs: "forget --prune --keep-tag keepme --keep-tag other --host=h\n",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			originalConfig := *cfg.Config
			defer func() { *cfg.Config = originalConfig }()

			bin := filepath.Join(t.TempDir(), "restic")
			require.NoError(t, os.WriteFile(bin, []byte(fakeResticScript), 0o755))
			t.Setenv("KEEP_TAGS", tc.keepTags)

			app := &cli.App{
				DisableSliceFlagSeparator: true,
				Before: func(c *cli.Context) error {
					cmd.SetAppLogger(c, logr.Discard())
					return nil
				},
				Commands: []*cli.Command{Command},
			}
			err := app.Run([]string{"k8up", "restic", "--prune", "--skipSnapshotSync", "--hostname", "h", "--resticRepository", "repo", "--resticBin", bin})
			require.NoError(t, err)

			args, err := os.ReadFile(bin + ".args")
			require.NoError(t, err)
			assert.Equal(t, tc.expectedArgs, string(args))
		})
	}
}
