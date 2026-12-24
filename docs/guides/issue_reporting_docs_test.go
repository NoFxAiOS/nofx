package guides_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestIssueReportingGuideExists verifies the zh-CN issue reporting guide is
// present and contains the sections required by the documentation bounty.
func TestIssueReportingGuideExists(t *testing.T) {
	path := filepath.Join("issue-reporting.zh-CN.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	content := string(data)

	requiredSections := []string{
		"报告前先收集什么",
		"如何截取有边界的日志片段",
		"脱敏检查清单",
		"截图卫生",
		"可直接复制的 Issue 模板",
		"虚构填写示例",
		"不要附带的内容",
		"先轮换，再报告",
	}
	for _, section := range requiredSections {
		if !strings.Contains(content, section) {
			t.Errorf("guide is missing required section %q", section)
		}
	}

	// The guide must be scoped as operations/reporting documentation only.
	if !strings.Contains(content, "运维与问题报告") {
		t.Error("guide must declare its operations/reporting-only scope")
	}
}

// TestIssueReportingGuideRedactionChecklist verifies the redaction checklist
// covers every secret type named in the issue.
func TestIssueReportingGuideRedactionChecklist(t *testing.T) {
	data, err := os.ReadFile("issue-reporting.zh-CN.md")
	if err != nil {
		t.Fatalf("failed to read guide: %v", err)
	}
	content := string(data)

	secretTypes := []string{
		"API Key",
		"API Secret",
		"JWT",
		"ENCRYPTION_KEY",
		"SETUP_TOKEN",
		"PASSWORD",
		"Cookie",
		"数据库",
		"WALLET_ADDRESS",
		"PRIVATE_KEY",
		"BALANCE",
		"EMAIL",
	}
	for _, secret := range secretTypes {
		if !strings.Contains(content, secret) {
			t.Errorf("redaction checklist is missing secret type %q", secret)
		}
	}

	// Placeholders must be used instead of real values.
	if !strings.Contains(content, "<EXCHANGE_API_KEY>") {
		t.Error("guide must show placeholder syntax for redacted values")
	}
}

// TestIssueReportingGuideHasNoTradingAdvice verifies the guide contains no
// trading advice, strategy recommendations, or earnings claims.
func TestIssueReportingGuideHasNoTradingAdvice(t *testing.T) {
	data, err := os.ReadFile("issue-reporting.zh-CN.md")
	if err != nil {
		t.Fatalf("failed to read guide: %v", err)
	}
	content := string(data)

	forbidden := []string{
		"建议买入",
		"建议卖出",
		"推荐策略",
		"稳定盈利",
		"保证收益",
		"收益率",
	}
	for _, phrase := range forbidden {
		if strings.Contains(content, phrase) {
			t.Errorf("guide must not contain trading advice or earnings claims: found %q", phrase)
		}
	}
}

// TestIssueReportingGuideInternalLinksResolve verifies every relative Markdown
// link in the guide points at a file that exists in the repository.
func TestIssueReportingGuideInternalLinksResolve(t *testing.T) {
	data, err := os.ReadFile("issue-reporting.zh-CN.md")
	if err != nil {
		t.Fatalf("failed to read guide: %v", err)
	}
	content := string(data)

	linkRe := regexp.MustCompile(`\]\(([^)#]+)(?:#[^)]*)?\)`)
	matches := linkRe.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		t.Fatal("expected at least one relative link in the guide")
	}

	for _, m := range matches {
		target := strings.TrimSpace(m[1])
		if target == "" || strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		resolved := filepath.Join(filepath.Dir("issue-reporting.zh-CN.md"), target)
		if _, err := os.Stat(resolved); err != nil {
			t.Errorf("internal link %q does not resolve to an existing file: %v", target, err)
		}
	}
}

// TestGuidesIndexLinksIssueReportingGuide verifies the zh-CN guides index
// links to the new guide.
func TestGuidesIndexLinksIssueReportingGuide(t *testing.T) {
	data, err := os.ReadFile("README.zh-CN.md")
	if err != nil {
		t.Fatalf("failed to read guides index: %v", err)
	}
	if !strings.Contains(string(data), "issue-reporting.zh-CN.md") {
		t.Error("guides index README.zh-CN.md must link to issue-reporting.zh-CN.md")
	}
}