package bot

import "testing"

func TestReplyModeCapabilities(t *testing.T) {
	tests := []struct {
		value          string
		privateAllowed bool
		groupAllowed   bool
	}{
		{value: "off"},
		{value: "private", privateAllowed: true},
		{value: "group_at", groupAllowed: true},
		{value: "all", privateAllowed: true, groupAllowed: true},
	}

	for _, test := range tests {
		mode, err := ParseReplyMode(test.value)
		if err != nil {
			t.Fatalf("parse mode %s: %v", test.value, err)
		}
		if mode.AllowsPrivate() != test.privateAllowed {
			t.Fatalf("mode %s private capability mismatch", test.value)
		}
		if mode.AllowsGroupAt() != test.groupAllowed {
			t.Fatalf("mode %s group capability mismatch", test.value)
		}
	}
}

func TestParseReplyModeRejectsUnknownMode(t *testing.T) {
	if _, err := ParseReplyMode("group"); err == nil {
		t.Fatal("expected invalid mode error")
	}
}

func TestPolicyRequiresAllowlistAndHonorsBlocklist(t *testing.T) {
	policy := NewPolicy(
		[]string{"10001", "10002"},
		[]string{"10002"},
		[]string{"20001"},
	)

	if !policy.AllowsPrivate("10001") {
		t.Fatal("expected allowlisted private user to be allowed")
	}
	if policy.AllowsPrivate("10002") {
		t.Fatal("expected blocklist to override private allowlist")
	}
	if policy.AllowsPrivate("10003") {
		t.Fatal("expected non-allowlisted private user to be denied")
	}
	if !policy.AllowsGroup("20001") {
		t.Fatal("expected allowlisted group to be allowed")
	}
}
