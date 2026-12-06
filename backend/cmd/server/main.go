package main

import (
	"fmt"
	"time"

	"url-shortener/internal/link"
)

func main() {
	now := time.Now().UTC()
	expiresAt := now.Add(time.Hour)

	shortLink, err := link.NewShortLink(
		"abc12345",
		"https://example.com",
		nil,
		&expiresAt,
		now,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(
		"Can redirect:",
		shortLink.CanRedirect(now),
	)

	fmt.Println(
		"Expired after two hours:",
		shortLink.IsExpired(
			now.Add(2*time.Hour),
		),
	)

	if err := shortLink.Delete(now); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Status:", shortLink.Status)
	fmt.Println("Version:", shortLink.Version)
	fmt.Println(
		"Can redirect:",
		shortLink.CanRedirect(now),
	)
}
