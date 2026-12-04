package main
import "fmt"

func main() {
	var n int	
	fmt.Scan(&n)

	if n <= 0 {
		fmt.Println("Invalid input")
		return
	}
	nums := make([]int, n)	
	for i := 0; i < n; i++ {
		fmt.Scan(&nums[i])
	}
	fmt.Println("Original slice:", nums)
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		nums[i], nums[j] = nums[j], nums[i]
	}

	fmt.Println("Reversed slice:", nums)
	sum := 0
	for _, val := range nums {
		sum += val
	}
	avg := float64(sum) / float64(n)
	fmt.Printf("Sum: %d\n", sum)
	fmt.Printf("Average: %.2f\n", avg)
	counts := map[string]int{
		"even": 0,
		"odd":  0,
	}
	for _, val := range nums {
		if val%2 == 0 {
			counts["even"]++
		} else {
			counts["odd"]++
		}
	}
	fmt.Println("Even count:", counts["even"])
	fmt.Println("Odd count:", counts["odd"])
}