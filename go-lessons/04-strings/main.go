package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	text := "Go 你好"
	fmt.Println("string:", text)
	fmt.Println("bytes:", len(text))
	fmt.Println("runes:", utf8.RuneCountInString(text))

	// Range decodes UTF-8 and gives both byte index and rune value.
	for index, runeValue := range text {
		fmt.Printf("%d: %q\n", index, runeValue)
	}

	fmt.Println("uppercase:", strings.ToUpper(text))
	fmt.Println("contains:", strings.Contains(text, "你好"))
	fmt.Println("fields:", strings.Fields("one  two\tthree"))

	parts := []string{"Go", "is", "practical"}
	fmt.Println("joined:", strings.Join(parts, " "))
}
