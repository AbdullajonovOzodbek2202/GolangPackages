package mystr

func Len(str string) int {
	count := 0

	for i := 0; i < len(str); i++ {
		count++
	}

	return count
}

func ToUpper(str string) string {

	newStr := ""

	for _, v := range str {
		if v >= 97 && v <= 122 {
			v = v - 32
			newStr = newStr + string(v)
		} else {
			newStr = newStr + string(v)
		}

	}

	return newStr

}

func ToLower(str string) string {
	newStr := ""

	for _, v := range str {

		if v >= 65 && v <= 90 {
			v = v + 32
			newStr = newStr + string(v)
		} else {
			newStr = newStr + string(v)
		}
	}

	return newStr
}

func Reverse(str string) string {

	length := Len(str)
	newStr := ""

	for i := length - 1; i >=0; i -- {
		newStr += string(str[i])
	}
	return  newStr

}

func NoSpaces(str string) string {
	newStr := ""

	for _, v := range str {
		if v == 32{
			continue
		}

		newStr = newStr + string(v)

	}

	return  newStr
}

func Contains(str,s string) bool {

	for _,v := range str {

		if string(v) == s {
			return true
		}

	}

	return false
}

func Split(str, belgi  string) []string {

	item := ""
	var res []string
	i := 0
	for _,v := range str {
		i ++
		
		if string(v) == belgi {

			res = append(res,item)
			item = ""

		} else if i > len(str) - 1 {

			item += string(v)
			res = append(res, item)

		}  else {
			item += string(v)
		}
	}


	return res
}

func WordCount(str string) int {

	res := 0
	for _,v := range str {
		if v == ' ' {
			res ++
		}
	}

	return res
}

func KattaHarf(str string) string {
	res := ""

	for i := 0; i < len(str); i ++ {

		if string(str[i]) == " " {

			res += string(str[i])
			res += string(str[i+1] - 32)
			i ++

		} else if string(str[i]) != " " && i == 0 {

			res += string(str[i] - 32)
		} else {

			res += string(str[i])
		}
	}

	return res
}

func IsPolindrome(str string) bool {
	res := ""
	
	for i := len(str)-1; i >= 0; i -- {
		res += string(str[i])
	}
	return res == str
}


