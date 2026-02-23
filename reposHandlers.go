package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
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

	req, err := MakePostRequest(fmt.Sprintf(RepoIssues, Username, NewIssue.repo), Username)

	if err != nil {
		fmt.Println("error making request")
	}

	jsonData, err := json.Marshal(NewIssue)
	if err != nil {
		fmt.Println("error marshaling json")
	}

	bodyReader := bytes.NewReader(jsonData)
	req.Body = io.NopCloser(bodyReader)
	req.ContentLength = int64(len(jsonData))

	fmt.Println(NewIssue)

	client := &http.Client{}
	resp, err := client.Do(req)

	if err != nil {
		fmt.Printf("Error making request %s", err)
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
