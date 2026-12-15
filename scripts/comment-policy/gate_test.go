package commentpolicy

import (
	"os/exec"
	"testing"
)

// TestCommentPolicyLedgerGate runs the gate in the package directory. A non-zero
// exit means a ledger invariant (ownership, counts, fingerprints, prose) is broken.
func TestCommentPolicyLedgerGate(t *testing.T) {
	cmd := exec.Command("bash", "gate.sh")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("comment-policy ledger gate failed: %v\n%s", err, out)
	}
	t.Logf("comment-policy ledger gate:\n%s", out)
}
