// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The normalizer's byte-level helpers.

package workload

func (n *normalizer) peek(k int) byte {
	if n.i+k < len(n.in) {
		return n.in[n.i+k]
	}
	return 0
}

func (n *normalizer) peekBack() byte {
	if n.i > 0 {
		return n.in[n.i-1]
	}
	return 0
}

// inWord says the digit at i continues an identifier, like the 2 in t2.
func (n *normalizer) inWord() bool {
	return n.i > 0 && isWordByte(n.in[n.i-1])
}

func (n *normalizer) skipLine() {
	for n.i < len(n.in) && n.in[n.i] != '\n' {
		n.i++
	}
}

func (n *normalizer) skipBlock() {
	n.i += 2
	for n.i < len(n.in) && !(n.in[n.i] == '*' && n.peek(1) == '/') {
		n.i++
	}
	n.i += 2
}

func (n *normalizer) skipWord(prefix int) {
	n.i += prefix
	for n.i < len(n.in) && isWordByte(n.in[n.i]) {
		n.i++
	}
}

func (n *normalizer) skipNumber() {
	for n.i < len(n.in) && (isDigit(n.in[n.i]) || n.in[n.i] == '.' ||
		n.in[n.i] == 'e' || n.in[n.i] == 'E') {
		n.i++
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isWordStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isWordByte(c byte) bool { return isWordStart(c) || isDigit(c) || c == '.' }
