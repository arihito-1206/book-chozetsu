package main

type RepalcerRule interface {
	Match(carry string, n int) bool
	Apply(carry string, n int) string
}
