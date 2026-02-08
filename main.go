package main

import(
	"fmt"
	"unicode"
	"strconv"
	"errors"
	"strings"
)

// Unpack returns the unpacked string or an error if the input is invalid.
func Unpack(str string) (string, error) {
	var (
		b strings.Builder
		prev rune
		escape bool
	)

	if str == "" {
		return "", nil
	}

	for _, r := range str {
		if escape {
			b.WriteRune(r)
			prev = r
			escape = false
			continue
		}

		if r == '\\' {
			escape = true
			continue
		}
		
		if unicode.IsDigit(r) {
			if prev == 0 {
				return "", errors.New("invalid string")
			}
			num, err := strconv.Atoi(string(r))
			if err != nil {
				return "", errors.New("invalid digit")
			}
			b.WriteString(strings.Repeat(string(prev), num-1))
			continue
		} 
		b.WriteRune(r)
		prev = r
	}

	if escape {
		return "", errors.New("invalid escape")
	}

	return b.String(), nil
}

func main() {
	tests := []string{
		"a4bc2d5e",
		"abcd",
		"45",
		"",
		"qwe\\4\\5",
		"qwe\\45",
	}

	for _, input := range tests {
		result, err := Unpack(input)
		if err != nil {
			fmt.Printf("Input: %q  Error: %v\n", input, err)
		} else {
			fmt.Printf("Input: %q  Output: %q\n", input, result)
		}
	}
}