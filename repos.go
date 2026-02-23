package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

var Token string
var Username string

func HandlePrivateRepos() error {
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

				err = HandleInteractiveLogin()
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

	return nil
}

func HandlePublicRepos() {
	GetUserToken()
	if Username == "" {
		fmt.Print("No token for github found, please enter Username to continue: ")
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			Username = strings.TrimSpace(string(scanner.Text()))
			break
		}
	}
	req, err := MakeGetRequest(UserRepos, Username)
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
		fmt.Printf("Request for repos failed %d", resp.StatusCode)
	}
	var repos []Repo

	if err := json.Unmarshal(body, &repos); err != nil {
		fmt.Print("error")
		os.Exit(1)
	}

	prettyJSON, err := json.MarshalIndent(repos, "", " ")
	if err != nil {
		fmt.Printf("error indenting %s", err)
	}

	fmt.Printf("Your repos: \n%s\n", string(prettyJSON))
}
