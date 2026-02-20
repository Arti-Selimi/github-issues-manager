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
