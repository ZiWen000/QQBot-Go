package bot

import "fmt"

type Policy struct {
	privateAllowlist map[string]struct{}
	privateBlocklist map[string]struct{}
	groupAllowlist   map[string]struct{}
}

func NewPolicy(privateAllowlist []string, privateBlocklist []string, groupAllowlist []string) *Policy {
	policy := &Policy{
		privateAllowlist: toSet(privateAllowlist),
		privateBlocklist: toSet(privateBlocklist),
		groupAllowlist:   toSet(groupAllowlist),
	}
	fmt.Println(
		"[BotPolicy] initialized, privateAllowlist =",
		len(policy.privateAllowlist),
		"privateBlocklist =",
		len(policy.privateBlocklist),
		"groupAllowlist =",
		len(policy.groupAllowlist),
	)
	return policy
}

func (p *Policy) AllowsPrivate(userID string) bool {
	if _, blocked := p.privateBlocklist[userID]; blocked {
		return false
	}
	_, allowed := p.privateAllowlist[userID]
	return allowed
}

func (p *Policy) AllowsGroup(groupID string) bool {
	_, allowed := p.groupAllowlist[groupID]
	return allowed
}

func toSet(values []string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value != "" {
			result[value] = struct{}{}
		}
	}
	return result
}
