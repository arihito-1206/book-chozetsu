package main

type NumberConverter struct {
	Rules []RepalcerRule
}

func (nc NumberConverter) Convert(n int) string {
	carry := ""
	for _, rule := range nc.Rules {
		if rule.Match(carry, n) {
			carry = rule.Apply(carry, n)
		}
	}
	return carry
}
