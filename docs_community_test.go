package main

import (
	"os"
	"strings"
	"testing"
)

// Regression test for the English translation of the community bounty guide
// (docs/community/bounty-guide.en.md, requested in issue #1617): make sure the
// translation exists, stays linked to its Chinese source, and keeps the same
// top-level section structure, and that the community README links to it.
func TestBountyGuideEnglishTranslation(t *testing.T) {
	en, err := os.ReadFile("docs/community/bounty-guide.en.md")
	if err != nil {
		t.Fatalf("docs/community/bounty-guide.en.md must exist: %v", err)
	}
	content := string(en)

	if !strings.Contains(content, "bounty-guide.md") {
		t.Error("translation must link back to the Chinese original bounty-guide.md")
	}

	wantHeadings := []string{
		"## 🎯 Publishing Steps",
		"## 💰 Setting the Bounty Reward",
		"## 📢 Promoting Your Bounty",
		"## 📋 Issue Management Best Practices",
		"## ⚠️ Notes",
		"## 📞 Need Help?",
	}
	for _, h := range wantHeadings {
		if !strings.Contains(content, h) {
			t.Errorf("translation missing expected section heading %q", h)
		}
	}

	readme, err := os.ReadFile("docs/community/README.md")
	if err != nil {
		t.Fatalf("docs/community/README.md must exist: %v", err)
	}
	if !strings.Contains(string(readme), "bounty-guide.en.md") {
		t.Error("docs/community/README.md must link to bounty-guide.en.md so English readers can find it")
	}
}
