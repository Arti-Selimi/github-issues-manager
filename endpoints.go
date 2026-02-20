package main

const (
	BaseURL         = "https://api.github.com"
	User            = BaseURL + "/user"
	UserRepos       = BaseURL + "/user/repos"
	PublicUserRepos = BaseURL + "/users/%s/repos"

	Issues     = BaseURL + "/issues"
	RepoIssues = BaseURL + "/repos/%s/%s/issues"
)
