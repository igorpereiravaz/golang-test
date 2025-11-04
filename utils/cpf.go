package utils

import "strconv"

func IsValidCPF(cpf string) bool {
	invalids := []string{
		"00000000000", "11111111111", "22222222222",
		"33333333333", "44444444444", "55555555555",
		"66666666666", "77777777777", "88888888888", "99999999999",
	}
	for _, invalid := range invalids {
		if cpf == invalid {
			return false
		}
	}

	if len(cpf) != 11 {
		return false
	}

	for t := 9; t < 11; t++ {
		sum := 0
		for i := 0; i < t; i++ {
			num, _ := strconv.Atoi(string(cpf[i]))
			sum += num * (t + 1 - i)
		}
		digit := (sum * 10) % 11
		if digit == 10 {
			digit = 0
		}
		expected, _ := strconv.Atoi(string(cpf[t]))
		if expected != digit {
			return false
		}
	}

	return true
}
