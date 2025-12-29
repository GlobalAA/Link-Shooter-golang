package utils

import (
	"errors"
	"math/rand"
	"net/url"
	"strings"
)

func GenerateShortLink(inputURL string) (string, error) {
	if _, err := url.ParseRequestURI(inputURL); err != nil {
		return "", err
	}

	if !strings.Contains(inputURL, "http") || !strings.Contains(inputURL, "https") {
		return "", &url.Error{Op: "parse", URL: inputURL, Err: errors.New("not supported prefix. must be http or https")}
	}

	actions := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	length := 6
	shortLink := make([]rune, length)

	for i := range shortLink {
		randomIndex := rand.Intn(len(actions))
		shortLink[i] = rune(actions[randomIndex])
	}

	return string(shortLink), nil
}
