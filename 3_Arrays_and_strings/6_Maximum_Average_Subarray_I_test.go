package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func findMaxAverage(nums []int, k int) float64 {
	currentWindowSum := 0

	for i := range k {
		currentWindowSum += nums[i]
	}

	maxSum := currentWindowSum

	for i := k; i < len(nums); i++ {
		currentWindowSum = currentWindowSum - nums[i-k] + nums[i]
		if currentWindowSum > maxSum {
			maxSum = currentWindowSum
		}
	}

	return float64(maxSum) / float64(k)
}

func Test_findMaxAverage(t *testing.T) {
	require.Equal(
		t,
		2.80000, // expected
		findMaxAverage([]int{4, 0, 4, 3, 3}, 5),
	)

	require.Equal(
		t,
		12.75000, // expected
		findMaxAverage([]int{1, 12, -5, -6, 50, 3}, 4),
	)

	require.Equal(
		t,
		9.00000, // expected
		findMaxAverage([]int{2, 7, 3, 4, 9, 4, 9, 2, 4, 7}, 1),
	)

	require.Equal(
		t,
		4.00000, // expected
		findMaxAverage([]int{0, 4, 0, 3, 2}, 1),
	)

	require.Equal(
		t,
		5.00000, // expected
		findMaxAverage([]int{5}, 1),
	)
}
