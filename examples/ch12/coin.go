package main

import "fmt"

// amountを作るのに必要な、硬貨の最小の枚数。作れなければ -1
func coinChange(coins []int, amount int) int {
	const inf = 1 << 60
	dp := make([]int, amount+1) // dp[x] = xを作る最小の枚数
	for x := 1; x <= amount; x++ {
		dp[x] = inf
		for _, c := range coins {
			if c <= x && dp[x-c]+1 < dp[x] {
				dp[x] = dp[x-c] + 1 // x-c を作ってから、cを1枚足す
			}
		}
	}
	if dp[amount] >= inf {
		return -1
	}
	return dp[amount]
}

func main() {
	fmt.Println(coinChange([]int{1, 5, 10, 25}, 63))
	fmt.Println(coinChange([]int{1, 3, 4}, 6))
	fmt.Println(coinChange([]int{2}, 3))
}
