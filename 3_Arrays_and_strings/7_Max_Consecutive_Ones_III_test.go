package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func longestOnes(nums []int, k int) int {
	left := 0
	zerosInWindow := 0
	maxLen := 0

	for right := range nums {
		if nums[right] == 0 {
			zerosInWindow++
		}

		for zerosInWindow > k {
			if nums[left] == 0 {
				zerosInWindow--
			}
			left++
		}

		windowLen := right - left + 1
		// windowLen := len(nums[left : right+1])
		if windowLen > maxLen {
			maxLen = windowLen
		}
	}

	return maxLen
}

func Test_longestOnes(t *testing.T) {
	require.Equal(t,
		5, // expected
		longestOnes([]int{1, 0, 1, 0, 0, 1, 1}, 2),
	)

	require.Equal(t,
		6, // expected
		longestOnes([]int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0}, 2),
	)

	require.Equal(t,
		10, // expected
		longestOnes([]int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1}, 3),
	)
}
