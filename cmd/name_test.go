package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNameCmd(t *testing.T) {
	for _, tc := range []struct {
		flags string
		want  string
	}{
		{"", "N N"},
		{"--first 2", "N N N"},
		{"--first 2 --hyphenate-first", "N-N N"},
		{"--last 2", "N N N"},
		{"--last 2 --hyphenate-last", "N N-N"},
		{"--first 3 --last 2 --hyphenate-first", "N-N-N N N"},
		{"--first 2 --last 3 --hyphenate-last", "N N N-N-N"},
		{"--first 2 --last 2 --hyphenate-first --hyphenate-last -g u", "N-N N-N"},
		{"--hyphenate-first --hyphenate-last", "N N"},
	} {
		t.Run(tc.flags, func(t *testing.T) {
			cmd := newNameCmd()
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetArgs(strings.Fields(tc.flags))

			require.NoError(t, cmd.Execute())
			pattern := strings.ReplaceAll(tc.want, "N", `[^ \n-]+`)
			assert.Regexp(t, "^"+pattern+"\n$", output.String())
		})
	}
}

func TestNameCmdRejectsInvalidCounts(t *testing.T) {
	for _, flags := range []string{"--first 0", "--first -1", "--last 0", "--last -1"} {
		t.Run(flags, func(t *testing.T) {
			cmd := newNameCmd()
			cmd.SetArgs(strings.Fields(flags))
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			assert.Error(t, cmd.Execute())
		})
	}
}
