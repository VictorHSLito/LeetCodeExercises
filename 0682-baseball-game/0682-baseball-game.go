func calPoints(operations []string) int {
    stack := make([]int, 0, len(operations))

	for _, op := range operations {
        if op == "+" {
            last := len(stack)
			stack = append(stack, (stack[last - 1] + stack[last - 2]))
		} else if op == "C" {
            stack = stack[:len(stack) - 1]
        } else if op == "D" {
            stack = append(stack, (2 * stack[len(stack) - 1]))
        } else {
            intNumber, _ := strconv.Atoi(op)
            stack = append(stack, intNumber)
        }
	}

	total := 0
	for i := range stack {
		total += stack[i]
	}

	return total
}