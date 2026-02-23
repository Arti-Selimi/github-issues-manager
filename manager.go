package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Welcome to github issues manager")
	fmt.Println("Please select what kind of repo you would like to manage the issues of")
	fmt.Println("1. Private repos")
	fmt.Println("2. Public repos")
	fmt.Println("3. Create Issue")
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		switch scanner.Text() {
		case "1":
			HandlePrivateRepos()
		case "2":
			HandlePublicRepos()
		case "3":
			CreateIssue()
		default:
			fmt.Printf("invalid input please try again")
		}
	}
}
