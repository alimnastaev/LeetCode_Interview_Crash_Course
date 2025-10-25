# Maximum Average Subarray I – Sliding Window Quiz (with Visuals & Worksheet)

This quiz is designed to test your understanding of the **sliding window** approach for solving the "Maximum Average Subarray I" problem on LeetCode.  
Remember: No coding is required—focus on reasoning, intuition, and mental modeling.

---

## Core Concept Questions

1. Why is the naive approach of checking every possible subarray of size `k` inefficient for large inputs?  
2. What key insight allows the sliding window method to run in **O(n)** time instead of **O(nk)**?  
3. How does the sliding window reuse information from the previous step instead of recalculating sums?  
4. What part of the problem constraints (array length, integer range, or value of `k`) makes the sliding window approach especially useful?  

---

## Mechanics of Sliding Window

5. suppose the current window covers indices `[i, i+k-1]`. Which elements are **removed** and **added** when sliding the window to `[i+1, i+k]`?  
6. How does the running sum update formula look when moving the window one step forward?  
7. Why is it sufficient to track the **maximum sum** rather than the maximum average during iteration?  
8. At what point should the division by `k` occur—each time the window moves, or only once at the end? Explain.  

---

## Tracing with Visual Windows

### Example 1  
Array = `[1, 12, -5, -6, 50, 3]`, `k = 4`

**Visual Sliding Window Movement:**

```
Window 1 → [1, 12, -5, -6]  | sum = 2
Window 2 → [12, -5, -6, 50] | sum = 51
Window 3 → [-5, -6, 50, 3]  | sum = 42
```

9. What is the initial window sum for the first `k` elements?  
10. After the first slide, which element drops out of the window, and which enters?  
11. Which window yields the maximum sum?  
12. What is the maximum average?  

---

### Example 2  
Array = `[5, 5, 5, 5, 5]`, `k = 2`

**Visual Sliding Window Movement:**

```
, 5, 5, 5       | sum = 10
5, , 5, 5       | sum = 10
5, 5, , 5       | sum = 10
5, 5, 5,        | sum = 10
```

13. What happens to the running sums across each slide?  
14. Why does the answer remain the same regardless of the window position?  

---

### Example 3  
Array = `[-1, -2, -3, -4]`, `k = 2`

**Visual Sliding Window Movement:**

```
[-1, -2], -3, -4   | sum = -3
-1, [-2, -3], -4   | sum = -5
-1, -2, [-3, -4]   | sum = -7
```

15. If all numbers are negative, what does the algorithm select as the maximum average?  
16. Why does tracking the maximum sum still work for negative values?  

---

## Edge Cases and Reasoning

17. What happens if `k` equals the length of the array?  
18. How does the sliding window behave if the array only has one element and `k = 1`?  
19. Could integer overflow be an issue in this problem, and why is it not a concern here?  
20. If two different subarrays have the same maximum average, does it matter which one is chosen? Why or why not?  

---

## Advanced Mental Model Checks

21. How would the sliding window strategy change if we wanted the **minimum average subarray** instead?  
22. If the array were streaming (arriving element by element), how would you adapt the sliding window algorithm to update results in real time?  
23. How does the memory usage of sliding window compare to storing all possible subarray sums?  
24. Why is the sliding window a more general technique than prefix sums for this specific problem?  
25. Can you explain in your own words why *one subtraction + one addition per step* is enough to capture all necessary window updates?

---

## Step-by-Step Dry Run Worksheet

Use this section to practice *by hand*. Fill in the blanks to strengthen intuition.  

### Worksheet 1  
Array = `[2, 3, 4, 2, 6, -1, 2, 5]`  
`k = 3`  

| Window | Elements           | Entered | Left | Running Sum | Average |
|--------|--------------------|---------|------|-------------|---------|
| 1      | [2, 3, 4]          |   -     |  -   |             |         |
| 2      | [3, 4, 2]          |   ?     |  ?   |             |         |
| 3      | [4, 2, 6]          |   ?     |  ?   |             |         |
| 4      | [2, 6, -1]         |   ?     |  ?   |             |         |
| 5      | [6, -1, 2]         |   ?     |  ?   |             |         |
| 6      | [-1, 2, 5]         |   ?     |  ?   |             |         |

**Questions:**  
- At which step did you get the maximum average?  
- How does your sum update from step to step?  

---

### Worksheet 2  
Array = `[1, -1, 5, -2, 3]`  
`k = 2`

| Window | Elements    | Entered | Left | Running Sum | Average |
|--------|-------------|---------|------|-------------|---------|
| 1      | [1, -1]     |         |      |             |         |
| 2      | [-1, 5]     |   ?     |  ?   |             |         |
| 3      | [5, -2]     |   ?     |  ?   |             |         |
| 4      | [-2, 3]     |   ?     |  ?   |             |         |

**Questions:**  
- Does the maximum average come from a mostly positive or mixed window in this case?  
- How do negatives influence your running sums?

---

## Reflection

- After solving with sliding window, do you *intuitively* understand why you don’t need to re-sum the entire subarray each time?  
- Which step of the sliding window felt hardest to reason about, and how might you make it easier mentally (e.g., visualization, tracing small arrays, or writing formulas)?  
