package main

import (
	"fmt"
	"url-shortener/internal/shortcode"
)

func main() {
	shortURL, err := shortcode.BuildURL(
		"https://short.ly/",
		"abc12345",
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(shortURL)
}
