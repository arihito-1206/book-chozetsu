package main

import "strconv"

type CyclicNumberRule struct {
	Base        int
	ReplaceMent string
}

// Match: 指定された数 n が Base の倍数であるかどうか
func (r CyclicNumberRule) Match(carry string, n int) bool {
	return n%r.Base == 0
}

// Apply; carry に Replacement を追加して返す
func (r CyclicNumberRule) Apply(carry string, n int) string {
	return carry + r.ReplaceMent
}

type PassThroughRule struct{}

// Match: まだ何も文字列が追加されていなければ適用可能
func (r PassThroughRule) Match(carry string, n int) bool {
	return carry == ""
}

// Apply: 値そのものを文字列に変換して返す
func (r PassThroughRule) Apply(carry string, n int) string {
	return strconv.Itoa(n)
}
