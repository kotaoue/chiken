package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSplitArgs(t *testing.T) {
	assert.Equal(t, []string{"-f=gif", "-T=Cock a doodle doo!", "-B"}, splitArgs(`-f=gif -T="Cock a doodle doo!" -B`))
	assert.Equal(t, []string{"-T=Hello!", "-m=4"}, splitArgs("-T=Hello! -m=4"))
}

func TestQuoteArg_RoundTrip(t *testing.T) {
	assert.Equal(t, "chiken", quoteArg("chiken"))
	for _, s := range []string{"chiken", "Cock a doodle doo!", `say "hi"`, `a \ b`, `a\b`} {
		assert.Equal(t, []string{"-T=" + s, "-B"}, splitArgs("-T="+quoteArg(s)+" -B"))
	}
}
