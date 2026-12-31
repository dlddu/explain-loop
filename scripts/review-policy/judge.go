// Command judge decides whether a pull request touches any manual-approval case.
//
// This program is not the SSOT of the cases: docs/review-policy.md is. The policy
// table holds the case IDs and their target paths; this program keeps only the set
// of case IDs it can decide and reads everything else from the policy document, so
// a case body never drifts between the document and the judge.
//
// Usage:
//
//	go run ./scripts/review-policy --policy docs/review-policy.md < paths.txt
//
// Exit codes:
//
//	0 — no manual-approval case was touched
//	1 — at least one case was touched (case ID and path are printed)
//	2 — undecidable (policy unreadable, case IDs disagree, no changed paths)
//
// The judge never approves anything. It only reports which case, if any, a human
// has to look at.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
)

// judgeCaseIDs is the set of case IDs this judge can decide. The policy document
// must declare exactly these IDs — a disagreement means the two sides drifted and
// the judge refuses to decide.
var judgeCaseIDs = []string{"MA1", "MA2"}

var (
	caseRowRe  = regexp.MustCompile(`^\|\s*(MA[0-9]+)\s*\|`)
	backtickRe = regexp.MustCompile("`([^`]+)`")
)

type caseRule struct {
	id       string
	targets  []string
	excludes []string
}

func main() {
	policy := flag.String("policy", "docs/review-policy.md", "수동 승인 정책 문서 경로")
	flag.Parse()

	rules, err := loadRules(*policy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: %v\n", err)
		os.Exit(2)
	}

	paths, err := readPaths(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "판정 불가: %v\n", err)
		os.Exit(2)
	}

	hits := map[string][]string{}
	for _, p := range paths {
		for _, rule := range rules {
			if matches(p, rule.targets) && !matches(p, rule.excludes) {
				hits[rule.id] = append(hits[rule.id], p)
			}
		}
	}

	if len(hits) == 0 {
		fmt.Printf("수동 승인 케이스 미접촉 (%d 경로)\n", len(paths))
		os.Exit(0)
	}

	ids := make([]string, 0, len(hits))
	for id := range hits {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, p := range hits[id] {
			fmt.Printf("%s\t%s\n", id, p)
		}
	}
	os.Exit(1)
}

// loadRules reads the case table of the policy document. The table row is
// "| ID | 대상 | 이유 |" — the target column carries the paths as backticked
// literals, and a leading "!" marks an exclusion.
func loadRules(policyPath string) ([]caseRule, error) {
	raw, err := os.ReadFile(policyPath)
	if err != nil {
		return nil, fmt.Errorf("정책 문서를 읽지 못했다 — %v", err)
	}

	var rules []caseRule
	declared := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		match := caseRowRe.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		cells := strings.Split(line, "|")
		// cells[0] is the empty string before the leading "|", cells[1] the ID
		// and cells[2] the target column.
		if len(cells) < 3 {
			return nil, fmt.Errorf("케이스 행 형식이 깨졌다 — %s", strings.TrimSpace(line))
		}
		rule := caseRule{id: match[1]}
		for _, token := range backtickRe.FindAllStringSubmatch(cells[2], -1) {
			p := strings.TrimSpace(token[1])
			switch {
			case p == "":
			case strings.HasPrefix(p, "!"):
				rule.excludes = append(rule.excludes, strings.TrimPrefix(p, "!"))
			default:
				rule.targets = append(rule.targets, p)
			}
		}
		if len(rule.targets) == 0 {
			return nil, fmt.Errorf("케이스 %s 에 대상 경로가 없다", rule.id)
		}
		if declared[rule.id] {
			return nil, fmt.Errorf("케이스 %s 가 정책 표에 두 번 있다", rule.id)
		}
		declared[rule.id] = true
		rules = append(rules, rule)
	}

	own := map[string]bool{}
	for _, id := range judgeCaseIDs {
		own[id] = true
	}
	if len(declared) != len(own) {
		return nil, fmt.Errorf("정책 케이스 %v != 판정기 케이스 %v", ids(declared), ids(own))
	}
	for id := range own {
		if !declared[id] {
			return nil, fmt.Errorf("정책 케이스 %v != 판정기 케이스 %v", ids(declared), ids(own))
		}
	}
	return rules, nil
}

// readPaths reads the changed paths from the given reader, one path per line.
func readPaths(in *os.File) ([]string, error) {
	seen := map[string]bool{}
	var paths []string
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		p := strings.TrimSpace(scanner.Text())
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		paths = append(paths, p)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("변경 경로 목록을 읽지 못했다 — %v", err)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("변경 경로가 비어 있다")
	}
	sort.Strings(paths)
	return paths, nil
}

// matches reports whether the path is covered by one of the patterns. A pattern
// holding "*" is a glob, a pattern ending with "/" is a directory prefix, and
// anything else is an exact path.
func matches(p string, patterns []string) bool {
	for _, pattern := range patterns {
		switch {
		case strings.Contains(pattern, "*"):
			if ok, err := path.Match(pattern, p); err == nil && ok {
				return true
			}
		case strings.HasSuffix(pattern, "/"):
			if strings.HasPrefix(p, pattern) {
				return true
			}
		case p == pattern:
			return true
		}
	}
	return false
}

func ids(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}
