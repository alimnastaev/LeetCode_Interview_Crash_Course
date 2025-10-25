package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func reverseString(s []string) {
	left := 0
	right := len(s) - 1

	for left < right {
		s[left], s[right] = s[right], s[left]

		left++
		right--
	}
}

func Test_reverseString(t *testing.T) {
	s := []string{"h", "e", "l", "l", "o"}

	reverseString(s)

	require.Equal(t, []string{"o", "l", "l", "e", "h"}, s)
}
