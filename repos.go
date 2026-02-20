package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

var Token string

func HandlePrivateRepos() {
	fmt.Println("Checking if you are already logged in with github...")

	cmd := exec.Command("gh", "auth", "token")

	output, err := cmd.Output()

	if err != nil {
		fmt.Printf("gh cli not found or not logged in %s\n", err)
		fmt.Println("You can install gh cli through you command line using brew,pip etc.")
		fmt.Println("If you have it already or if you've just installed it you can either log in manually or press Y/N here")
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			if scanner.Text() == "y" || scanner.Text() == "Y" {
				fmt.Println("Executing log in")

				err = handleInteractiveLogin()
				if err != nil {
					fmt.Printf("Error while logging in %s", err)
					os.Exit(1)
				}
				output, err = exec.Command("gh", "auth", "token").Output()

				if err != nil {
					fmt.Println("Token not found, please try again")
					os.Exit(1)
				}
				break
			}
		}
	}

	Token = strings.TrimSpace(string(output))

}

func HandlePublicRepos() {
	req, err := makeGetRequest(UserRepos)
	if err != nil {
		fmt.Printf("request failed %s", err)
	}
	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		fmt.Printf("Errr fetching repos %s", err)
		os.Exit(1)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("Request for repos failed %s", resp.StatusCode)
	}
	fmt.Printf("Your repos: \n %s", body)
}

func handleInteractiveLogin() error {
	cmd := exec.Command("gh", "auth", "login")

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	defer os.Stdin.Sync()
	return cmd.Run()
}

func makeGetRequest(url string) (*http.Request, error) {
	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		fmt.Printf("Error making request %s", err)
		os.Exit(1)
	}

	err = getUserToken()

	if err != nil {
		fmt.Println("No token found")
		os.Exit(1)
	}
	req.Header.Set("Authorization", "Bearer "+Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	return req, nil
}

func getUserToken() error {
	cmd := exec.Command("gh", "auth", "token")

	output, err := cmd.Output()

	if err != nil {
		return err
	}

	Token = strings.TrimSpace(string(output))

	return nil
}
