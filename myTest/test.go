package main

import "fmt"

type user struct {
	Name string
	Age  int
}

var U1 = User{Name: "Alice", Age: 30}

func sum(nums []int) int {
	// твой код
	ans := 0
	for i := 0; i < len(nums); i++ {
		ans += nums[i]
	}
	return ans
}

func mfain() {
	// твой код
	fmt.Println(sum([]int{1, 2, 3, 4, 5}))
}
