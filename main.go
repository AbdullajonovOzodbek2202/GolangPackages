package main

import (
	"fmt"
	"project/myMath"
	mystr "project/myStr"
)

func main() {
	var a, b float64
	var roots int
	roots = 100
	factorial := 5
	resSquare := myMath.Square(roots)
	a, b = 125, 18
	max := myMath.Max(roots, resSquare)
	min := myMath.Min(roots, resSquare)
	x1, y1 := 4, 3
	n := 7
	resPrime := myMath.IsPrime(n)
	res, err := myMath.Root(roots)
	x := myMath.Percent(a, b)
	resFac := myMath.Factorial(factorial)

	fmt.Println(x)

	if err != nil {

		fmt.Println("Xato:", err)
		return

	}

	fmt.Println(roots, " ning ildizi: ", res)

	fmt.Println(resSquare)

	fmt.Println(max)

	fmt.Println(min)

	fmt.Println(resFac)

	resPower := myMath.Power(x1, y1)

	fmt.Println(resPower)

	fmt.Println(resPrime)

	fmt.Println(myMath.Abs(-10))

	fmt.Println(mystr.Len("abc"))

	newStr := mystr.ToUpper("  $ maktab")
	str := mystr.ToLower("OZodbek#")

	fmt.Println(newStr)
	fmt.Println(str)

	str1 := mystr.Reverse("  Golang  ")

	fmt.Println(str1)

	str1 = "  golang  "

	fmt.Println(mystr.NoSpaces(str1))

	fmt.Println(mystr.Contains(str1,"a"))

	resSplit := mystr.Split("Men Golang dasturlash tilini o'rganyapman", " ")

	fmt.Println(resSplit)

	resWordCount := mystr.WordCount("Men golang dastrulash tilini o'rganyapmanv ")

	fmt.Println(resWordCount)
	
	resKattaHarf := mystr.KattaHarf("hello world nma gap")

	fmt.Println(resKattaHarf)

	resPolindrome := mystr.IsPolindrome("level") 

	fmt.Println(resPolindrome)

}
