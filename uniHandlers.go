package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

func HandleInteractiveLogin() error {
	cmd := exec.Command("gh", "auth", "login")

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	defer os.Stdin.Sync()
	return cmd.Run()
}

func MakeGetRequest(url, username string) (*http.Request, error) {
	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		fmt.Printf("Error making request %s", err)
		os.Exit(1)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	if username != "" {
		newUrl := fmt.Sprintf(PublicUserRepos, username)
		req, err = http.NewRequest("GET", newUrl, nil)

		if err != nil {
			fmt.Print("Error making request")
			os.Exit(1)
		}

		req.Header.Set("User-Agent", username)

		return req, nil
	}

	err = GetUserToken()

	if err != nil {
		fmt.Println("No token found")
		os.Exit(1)
	}
	req.Header.Set("Authorization", "Bearer "+Token)
	return req, nil
}

func GetUserToken() error {
	cmd := exec.Command("gh", "auth", "token")

	output, err := cmd.Output()

	if err != nil {
		return err
	}

	Token = strings.TrimSpace(string(output))

	return nil
}
