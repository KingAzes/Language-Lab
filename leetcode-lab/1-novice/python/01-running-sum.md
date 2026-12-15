---
stage: novice
language: python
topic: running-sum-1d-array
pattern: prefix-sum
---

# Running Sum of 1D Array

Given an array `nums`, return `runningSum` where `runningSum[i]` is the sum of `nums[0] + nums[1] + ... + nums[i]`.

## 1. Fundamentals

A **prefix sum** (running sum) accumulates values from left to right in a single pass. Computing each index `i` in `O(n)` time and `O(1)` extra space (when updating in place) avoids recomputing sums from index `0` every time.

## 2. How-To

* Use `enumerate(nums, start=1)` or a standard `for i in range(len(nums)):` loop to track indices cleanly.
* Mutating a copy (`res = list(nums)`) keeps the caller's input list untouched while still using `O(n)` output space.
* Avoid mutating shared input lists in place if downstream tests reuse the same `nums` variable.

## 3. Cases & Edge Cases

| Input `nums` | Expected Output | Notes |
| --- | --- | --- |
| `[1, 2, 3, 4]` | `[1, 3, 6, 10]` | Standard positive integers |
| `[1, 1, 1, 1, 1]` | `[1, 2, 3, 4, 5]` | Repeated values |
| `[3, 1, 2, 10, 1]` | `[3, 4, 6, 16, 17]` | Mixed step sizes |
| `[]` | `[]` | Empty array boundary case |
| `[-5, 2, -1]` | `[-5, -3, -4]` | Negative numbers supported |

## 4. Code & Verification

```python
from typing import List


def running_sum(nums: List[int]) -> List[int]:
    total = 0
    result: List[int] = []
    for x in nums:
        total += x
        result.append(total)
    return result


if __name__ == "__main__":
    assert running_sum([1, 2, 3, 4]) == [1, 3, 6, 10]
    assert running_sum([]) == []
    assert running_sum([-5, 2, -1]) == [-5, -3, -4]
    print("Python tests passed.")