package versioncomparator_test

import (
	"testing"

	vcmp "github.com/rawnly/autoupdate/pkg/versioncomparator"
)

func TestSanitizer(t *testing.T) {
	cmp := vcmp.Semver{}

	matrix := [][]string{
		{"v2.0.0", "v2.0.0"},
		{"2.0.0", "v2.0.0"},
	}

	for _, testcase := range matrix {
		result := cmp.Sanitize(testcase[0])
		if result != testcase[1] {
			t.Fatalf("expected '%s' got '%s'", testcase[1], result)
		}
	}
}
