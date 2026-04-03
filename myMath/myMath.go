package myMath

import "errors"

func Percent(a,b float64) float64 {

	if a == 0 || b == 0 {
		return 0
	}

	return a * b / 100
}

func Root(x int) (int, error) {

	if x < 0 {
		return 0, errors.New("manfiy son uchun ildiz yo‘q")
	}

	for i := 0; i < x; i ++ {
		if i * i == x {
			return i, nil
		} else if  i * i > x {
			return 0, errors.New("Bunday sonning ildiz yo'q")
		} else {
			continue
		}
	}

	return 0, nil

}

func Square(x int ) int {
	return x*x
}

func Max(a, b int) int {

	if a >= b {
		return a
	}

	return b
}

func Min(a, b int) int {

	if a >= b {
		return b
	}

	return a
}

func Factorial(a int) int {

	res := 1

	for i := 1; i <= a; i ++ {
		res = res * i
	}

	return res
}

func Power(a,b int) int {

	if b == 0 {
		return 1
	} else if a == 0 {
		 return 0
	}

	res := 1

	for i := 1; i <= b; i ++ {
		res = res * a
	}

	return res

}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func Abs(n int) int {

	if n < 0 {
		return n * (-1)
	}

	return n
}

func Sum(arr []int) int {
	res := 0
	for _, v := range arr {
		res += v
	}
	return res
}

