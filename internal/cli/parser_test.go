package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	sessionID      = "4th2w29y76ozr1zthqah9dbnm"
	defaultProfile = "default"
	profile        = "work"
	resumeFlag     = "-resume"
	debugFlag      = "-debug"
	otherFlag      = "-verbose"
)

func TestParse(t *testing.T) {
	t.Run("reads the profile, the session to resume and the debug mode", func(t *testing.T) {
		cases := map[string]struct {
			args     []string
			expected Args
		}{
			"nothing":             {args: nil, expected: Args{Profile: defaultProfile}},
			"profile only":        {args: []string{profile}, expected: Args{Profile: profile}},
			"resume only":         {args: []string{resumeFlag, sessionID}, expected: Args{Profile: defaultProfile, SessionID: sessionID}},
			"profile then resume": {args: []string{profile, resumeFlag, sessionID}, expected: Args{Profile: profile, SessionID: sessionID}},
			"debug only":          {args: []string{debugFlag}, expected: Args{Profile: defaultProfile, Debug: true}},
			"profile then debug":  {args: []string{profile, debugFlag}, expected: Args{Profile: profile, Debug: true}},
			"debug then resume":   {args: []string{debugFlag, resumeFlag, sessionID}, expected: Args{Profile: defaultProfile, SessionID: sessionID, Debug: true}},
			"resume then debug":   {args: []string{resumeFlag, sessionID, debugFlag}, expected: Args{Profile: defaultProfile, SessionID: sessionID, Debug: true}},
			"profile, resume and debug": {
				args:     []string{profile, resumeFlag, sessionID, debugFlag},
				expected: Args{Profile: profile, SessionID: sessionID, Debug: true},
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				// when
				result, err := Parse(tc.args)
				// then
				require.NoError(t, err)
				assert.Equal(t, &tc.expected, result)
			})
		}
	})

	t.Run("asks for help", func(t *testing.T) {
		for _, flag := range []string{"-help", "--help", "-h"} {
			t.Run(flag, func(t *testing.T) {
				// when
				result, err := Parse([]string{flag})
				// then
				require.NoError(t, err)
				assert.Equal(t, &Args{Profile: defaultProfile, Help: true}, result)
			})
		}
	})

	t.Run("rejects a malformed command line and names the argument", func(t *testing.T) {
		cases := map[string]struct {
			args     []string
			rejected string
		}{
			"unknown flag":                {args: []string{otherFlag}, rejected: otherFlag},
			"resume without a session":    {args: []string{resumeFlag}, rejected: resumeFlag},
			"profile then a session":      {args: []string{profile, sessionID}, rejected: sessionID},
			"flag then resume":            {args: []string{otherFlag, resumeFlag, sessionID}, rejected: otherFlag},
			"profile then another flag":   {args: []string{profile, otherFlag, sessionID}, rejected: otherFlag},
			"more arguments than allowed": {args: []string{profile, resumeFlag, sessionID, "extra"}, rejected: "extra"},
			"debug twice":                 {args: []string{debugFlag, debugFlag}, rejected: debugFlag},
			"debug then resume alone":     {args: []string{debugFlag, resumeFlag}, rejected: resumeFlag},
			"debug between resume and id": {args: []string{resumeFlag, debugFlag, sessionID}, rejected: sessionID},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				// when
				result, err := Parse(tc.args)
				// then
				require.ErrorIs(t, err, ErrUsage)
				require.EqualError(t, err, "invalid command line: "+tc.rejected)
				assert.Nil(t, result)
			})
		}
	})
}

func TestUsage(t *testing.T) {
	t.Run("writes the usage text", func(t *testing.T) {
		// given
		var out strings.Builder
		expected := "Usage: joe [profile] [-resume <id>] [-debug]\n" +
			"\n" +
			"       profile   string   name of the profile (defaults to 'default')\n" +
			"       -resume   string   id of an exported session to resume\n" +
			"       -debug             save each subagent run to /srv/config/joe/debug\n" +
			"       -help              this message\n"
		// when
		Usage(&out, "/srv/config/joe/debug")
		// then
		assert.Equal(t, expected, out.String())
	})
}
