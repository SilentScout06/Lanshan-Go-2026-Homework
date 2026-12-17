package calc

func CalcFactory(operate string) func(int, int) int {
	switch operate {
	case "+":
		return func(a, b int) int {
			return a + b
		}
	case "-":
		return func(a, b int) int {
			return a - b
		}
	case "*":
		return func(a, b int) int {
			return a * b
		}
	case "/":
		return func(a, b int) int {
			if b != 0 {
				return a / b
			} else {
				return 0
			}
		}
	default:
		return nil
	}
}
