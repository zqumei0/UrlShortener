package shortcode

import (
	"errors"
	"strings"
)

func BuildURL(baseURL string, code string) (string, error) {
	if baseURL == "" {
		return "", errors.New("base URL is empty")
	}

	if code == "" {
		return "", errors.New("code is empty")
	}

	return strings.TrimRight(baseURL, "/") + "/" + code, nil
}
