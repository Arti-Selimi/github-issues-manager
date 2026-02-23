package main

import "time"

type Owner struct {
	Login string
	Id    int64
}

type Repo struct {
	Id          int64
	Name        string
	Owner       Owner
	URL         string
	CreatedAt   time.Time
	LastUpdated time.Time
	Language    string
	HasIssues   bool
}

type Issue struct {
	Owner     string   `json:"owner"`
	Repo      string   `json:"repo"`
	Title     string   `json:"title"`
	Assignees []string `json:"assignees"`
	Milestone int      `json:"milestone,omitempty"`
	Labels    []string `json:"labels"`
	Body      string   `json:"body"`
}
