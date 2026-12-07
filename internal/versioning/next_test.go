package versioning

import (
	"testing"

	"github.com/tavercot/veru/internal/testgit"
)

func TestNextFromGitHistory(t *testing.T) {
	git := testgit.Init(t)
	runTestCommit(git, "chore: initialize")
	assertVersion(t, "without a bump", Next, "0.0.0")

	runTestCommit(git, "feat: add the first option")
	assertVersion(t, "without a tag", Next, "0.1.0")
	git("tag", "v1.10.3")
	assertVersion(t, "at the selected tag", Next, "1.10.3")

	runTestCommit(git, "Feat(cli): add an option")
	runTestCommit(git, "fix: correct the output")
	assertVersion(t, "with feature and fix", Next, "1.11.0")
	runTestCommit(git, "refactor(cli)!: remove an option")
	runTestCommit(git, "feat: add a replacement")
	assertVersion(t, "with breaking change and feature", Next, "2.0.0")
}

func TestNextPromotesPrerelease(t *testing.T) {
	git := testgit.Init(t)
	runTestCommit(git, "chore: initialize")
	git("tag", "v1.3.0-rc.1")
	assertVersion(t, "at the RC tag", Next, "1.3.0")

	runTestCommit(git, "docs: update the changelog")
	assertVersion(t, "with no qualifying commits after the RC", Next, "1.3.0")
	assertVersion(t, "current still reports the RC", Current, "1.3.0-rc.1")

	runTestCommit(git, "feat: add an option")
	assertVersion(t, "with a feature after the RC", Next, "1.4.0")
}

func TestClassifyCommit(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    versionBump
	}{
		{"mixed-case feature", "Feat(cli): add a command", minorBump},
		{"uppercase fix", "FIX: correct the output", patchBump},
		{"anchored type", "docs: describe feat: and fix: prefixes", noBump},
		{"breaking header", "refactor(cli)!: remove a command", majorBump},
		{"standalone footer", "docs: update the API\n\nBREAKING CHANGE: remove an example API", majorBump},
		{"footer after body", "fix: update the API\r\n\r\nThe public API changed.\r\n\r\nRefs #42\r\nBREAKING-CHANGE: remove a field\r\n  and its accessor\r\n", majorBump},
		{"breaking entry followed by a reference in the same footer", "fix: remove the old API\n\nBREAKING CHANGE: remove a field\n  Use the new accessor instead.\nRefs: #42", majorBump},
		{"breaking entry before the final footer block", "fix: remove the old API\n\nBREAKING CHANGE: remove a field\n  Use the new accessor instead.\n\nRefs: #42", patchBump},
		{"body example", "docs: explain commit syntax\n\nFor example:\nBREAKING CHANGE: sample syntax\nThis line continues the paragraph.", noBump},
		{"body example before footer", "fix: explain commit syntax\n\nBREAKING CHANGE: sample syntax\n\nRefs: #42", patchBump},
		{"body example with explanation before footer", "docs: explain commit syntax\n\nBREAKING CHANGE: sample syntax\n\nThe line above is an example.\n\nRefs: #42", noBump},
		{"body example with trailer-like heading", "docs: explain commit syntax\n\nExample: the following line is sample syntax\nBREAKING CHANGE: this is an example\nIt changes no public API.\n\nRefs: #42", noBump},
		{"body example in the final paragraph", "docs: explain commit syntax\n\nExample: the following line is sample syntax\nBREAKING CHANGE: this is an example\nIt changes no public API.", noBump},
		{"breaking token with issue separator", "docs: update the API\n\nBREAKING-CHANGE #42", noBump},
		{"empty footer", "fix: correct the output\n\nBREAKING CHANGE:", patchBump},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyCommit(tt.message); got != tt.want {
				t.Errorf("classifyCommit(%q) = %v, want %v", tt.message, got, tt.want)
			}
		})
	}
}
