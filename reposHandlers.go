package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
)

var NewIssue Issue

func CreateIssue() {
	fmt.Println("fetching user...")
	GetUserToken()

	cmd := exec.Command("gh", "api", "user", "-q", ".login")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("Error: %v, Stderr: %s\n", err, stderr.String())
		return
	}

	Username = strings.TrimSpace(string(output))
	fmt.Printf("Found user: %s\n", Username)

	MakeIssueBody()

	req, err := MakePostRequest(fmt.Sprintf(RepoIssues, Username, NewIssue.Repo), Username)
	if err != nil {
		fmt.Println("error making request")
		return
	}

	jsonData, err := json.Marshal(NewIssue)
	if err != nil {
		fmt.Println("error marshaling json")
		return
	}

	req.Body = io.NopCloser(bytes.NewReader(jsonData))
	req.ContentLength = int64(len(jsonData))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request %s\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %s\n", err)
		return
	}

	if resp.StatusCode != http.StatusCreated {
		fmt.Printf("Error %d: %s\n", resp.StatusCode, string(body))
		return
	}

	fmt.Printf("Success! Issue created.\nResponse: %s\n", string(body))
}
