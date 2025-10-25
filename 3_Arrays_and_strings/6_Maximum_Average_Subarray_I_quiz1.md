
# 🧩 Active Recall Worksheet: Sliding Window — Maximum Average Subarray I

---

## Part 1 – Core Mechanics

1. Why can we use a sliding window instead of checking all subarrays explicitly?  
   → _____________________________

2. If `k = 3` and `nums = [1, 12, -5, -6, 50, 3]`:  
   - First window sum = ______  
   - After sliding once, updated sum = ______  
   - Update rule: `new_sum = old_sum - ______ + ______`

3. Why track **maximum sum** instead of averages directly?  
   → _____________________________

---

## Part 2 – Step-by-Step Dry Run

For `nums = [5, -1, 3, 2, 7]`, `k = 2`:  

1. First window sum = ______  
2. After sliding once, new sum = ______  
3. Total number of windows = ______  
4. Subarray indices with max average = ______  

👉 **Practice dry run challenge**  
`nums = [2, 6, -1, 4, -2, 5]`, `k = 3`  
Fill the table:

| Window indices | Elements      | Sum  |  
|----------------|---------------|------|  
| [0..2]         | ___           | ___  |  
| [1..3]         | ___           | ___  |  
| [2..4]         | ___           | ___  |  
| [3..5]         | ___           | ___  |  

Which window has max average? → ______  

---

## Part 3 – Edge Cases

1. If `k = 1`, sliding window behaves like: _____________________________  
2. If `k = len(nums)`, answer reduces to: _____________________________  
3. If all numbers are negative, does it still work? Why? → ______  
4. With large positives + small negatives, update rule changes? (Yes/No) → ______  

---

## Part 4 – Trickier Reasoning

1. True or False: "Window sum always increases." → ______. Why? → ______  
2. If `nums = [0, 0, 0, 0]`, `k = 2`, max average = ______  
3. Bug: You forget to subtract the outgoing element. What happens? → ______  
4. Why time complexity = O(n), not O(nk)? → ______  
5. Space complexity = O(___), can it be reduced? → ______  

---

## Part 5 – Meta Understanding

1. Explain in one sentence to a beginner:  
   → _____________________________

2. Sliding window vs brute force:  
   → _____________________________

3. Invariant maintained while sliding:  
   → _____________________________

---

## Part 6 – Harder “What-If” Variants

1. If `k` can be any length, sliding window fails. Which algorithm instead? → ______  
2. If `k` changes per query, how to answer efficiently? → ______  
3. If maximizing **sum** instead of average with fixed `k`, algorithm change? (Yes/No) → ______  
4. Streaming array (infinite input, one pass). How adapt window? → ______  
5. Bonus: When would a **deque** be more useful than sum tracking? → ______  

---

✅ **Instructions:**

- Use this as a worksheet to fill in blanks.
- Or import as flashcards into Anki (Q/A format).  
- Self-test by covering answers, filling in, and checking later.  
