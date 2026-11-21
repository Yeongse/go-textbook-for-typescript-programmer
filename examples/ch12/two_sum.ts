function twoSum(nums: number[], target: number): number[] {
  const index = new Map<number, number>(); // 値 → 添字
  for (let i = 0; i < nums.length; i++) {
    const j = index.get(target - nums[i]);
    if (j !== undefined) {
      return [j, i];
    }
    index.set(nums[i], i);
  }
  return [];
}

console.log(twoSum([2, 7, 11, 15], 9));
console.log(twoSum([3, 2, 4], 6));
