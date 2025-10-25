# 🧠 Maximum Average Subarray I - Mental Model Quiz

## 🎯 Problem Understanding

### Question 1 [Conceptual]
Given array [1,12,-5,-6,50,3] and k=4, there are exactly 3 possible subarrays of length 4. 
What are they? Calculate their averages mentally and identify which has the maximum average.

<details>
<summary>💡 Show Hint</summary>
Think about where each subarray starts and ends. The first starts at index 0, the second at index 1, etc.
</details>

---

### Question 2 [Edge Cases]
What happens when k equals the array length? What about when k=1? 
How do these cases affect your algorithm's approach?

<details>
<summary>💡 Show Hint</summary>
When k equals array length, there's only one possible subarray. When k=1, you're looking for the maximum single element.
</details>

---

## 🔄 Sliding Window Mechanics

### Question 3 [Algorithm]
In the naive approach, you calculate the sum of each k-length subarray from scratch. 
How many additions do you perform for an array of length n with window size k?
What's the time complexity?

<details>
<summary>💡 Show Hint</summary>
Count: (n-k+1) subarrays × k additions each. This gives O(n×k) time complexity.
</details>

---

### Question 4 [Optimization]
The sliding window technique avoids recalculating sums from scratch. 
When moving from subarray [i...i+k-1] to [i+1...i+k], what exactly changes?
How many operations does this require?

<details>
<summary>💡 Show Hint</summary>
You lose nums[i] and gain nums[i+k]. Just 2 operations: subtract one element, add another.
</details>

---

### Question 5 [Visualization]
Trace through [7,4,5,8,2,6,3] with k=3. Show the window position, which element is removed, 
which is added, and the running sum after each slide.

```
Initial: [7,4,5] → sum = 16
Window 1→2: Remove ?, Add ?, Sum = ?
Window 2→3: Remove ?, Add ?, Sum = ?
Window 3→4: Remove ?, Add ?, Sum = ?
Window 4→5: Remove ?, Add ?, Sum = ?
```

<details>
<summary>💡 Show Hint</summary>
Track what's at the "left edge" leaving and "right edge" entering the window.
</details>

---

## 🚨 Common Pitfalls

### Question 6 [Implementation]
A student writes: "I'll track maxSum and update it every time I slide the window."
What's wrong with this approach? What should they track instead?

<details>
<summary>💡 Show Hint</summary>
They're tracking sum, but the problem asks for average. However, since k is constant, comparing sums is equivalent to comparing averages.
</details>

---

### Question 7 [Boundary Conditions]
In your sliding window loop, what are the correct start and end conditions? 
If you use "i" as your window start position, what values should i range over?

<details>
<summary>💡 Show Hint</summary>
If i is the start position, the window is [i...i+k-1]. The last valid start is when i+k-1 = n-1, so i ≤ n-k.
</details>

---

## 🔬 Deep Understanding

### Question 8 [Invariants]
What invariant (property that always stays true) does the sliding window maintain?
How does this invariant help ensure correctness?

<details>
<summary>💡 Show Hint</summary>
The window always contains exactly k consecutive elements. This ensures we examine every possible k-length subarray exactly once.
</details>

---

### Question 9 [Space-Time Tradeoff]
Could you solve this problem using O(1) extra space? What about if you needed to 
return the actual subarray (not just the average) - how would this change your approach?

<details>
<summary>💡 Show Hint</summary>
Current solution uses O(1) space. Returning the subarray would require storing the best starting index, still O(1).
</details>

---

### Question 10 [Pattern Recognition]
This problem is a template for many sliding window problems. What other problems 
could use the exact same sliding window pattern with minor modifications?

<details>
<summary>💡 Show Hint</summary>
Maximum sum subarray of size k, minimum average subarray, find all averages of size k subarrays, etc.
</details>

---

## 🎉 Mental Model Check Complete!

Once you've worked through these questions, you should have a solid understanding of:

- **Problem decomposition** - Breaking down the problem into manageable pieces
- **Window mechanics** - How the sliding window moves and what changes
- **Optimization reasoning** - Why sliding window is better than brute force
- **Edge cases** - Boundary conditions and special scenarios
- **Implementation details** - Loop bounds, variable tracking, etc.

### Key Takeaways:
1. **Sliding Window Pattern**: Remove one element from the left, add one to the right
2. **Efficiency Gain**: O(n) vs O(n×k) by avoiding redundant calculations
3. **Invariant Maintenance**: Always exactly k elements in the window
4. **Edge Case Awareness**: Handle k=1, k=n, and array bounds carefully
5. **Template Recognition**: This pattern applies to many fixed-size window problems

### Practice Strategyz:
- Work through examples by hand first
- Trace the algorithm step-by-step
- Identify what changes between iterations
- Verify boundary conditions
- Consider variations of the problem

Good luck with your implementation! 🚀