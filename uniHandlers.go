package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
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

func MakePostRequest(url, username string) (*http.Request, error) {
	req, err := http.NewRequest("POST", url, nil)

	if err != nil {
		fmt.Printf("Error making request %s", err)
		os.Exit(1)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", "application/json")
	if username == "" {
		fmt.Print("Username missing, please enter a valid username: ")
		scanner := bufio.NewScanner(os.Stdin)

		for scanner.Scan() {
			username = scanner.Text()
		}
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

func MakeIssueBody() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter issue title: ")
	titleRaw, _ := reader.ReadString('\n')
	title := strings.TrimSpace(titleRaw)

	fmt.Print("Enter issue assignees (split with \",\"): ")
	assigneesRaw, _ := reader.ReadString('\n')
	assignees := strings.Split(strings.TrimSpace(assigneesRaw), ",")

	fmt.Print("Enter issue labels (split with \",\"): ")
	tagsRaw, _ := reader.ReadString('\n')
	tags := strings.Split(strings.TrimSpace(tagsRaw), ",")

	fmt.Print("Enter repo name: ")
	repoRaw, _ := reader.ReadString('\n')
	repo := strings.TrimSpace(repoRaw)

	fmt.Print("Enter description: ")
	description, _ := reader.ReadString('\n')
	body := strings.TrimSpace(description)

	fmt.Print("Enter milestone (number): ")
	milestoneRaw, _ := reader.ReadString('\n')
	milestone, err := strconv.Atoi(strings.TrimSpace(milestoneRaw))
	if err != nil {
		fmt.Println("Warning: invalid milestone number, defaulting to 0")
		milestone = 0
	}

	output, _ := exec.Command("gh", "api", "user", "-q", ".login").Output()
	Username = strings.TrimSpace(string(output))

	NewIssue = Issue{
		Owner:     Username,
		Repo:      repo,
		Title:     title,
		Assignees: assignees,
		Milestone: milestone,
		Labels:    tags,
		Body:      body,
	}
}
