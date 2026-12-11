func twoSum(numbers []int, target int) []int {
	i, j := 0, len(numbers) - 1

	for {
		sum := numbers[i] + numbers[j]

		if sum == target {
			return []int{i+1, j+1}
		}

		if sum > target {
			j = j - 1
		}

		if sum < target {
			i = i + 1
		}
	}

	return []int{0, 0}
}
