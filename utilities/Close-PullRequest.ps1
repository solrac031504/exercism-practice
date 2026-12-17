<#
.SYNOPSIS
Merges all open pull requests in a GitHub repository.

.DESCRIPTION
Lists the open pull requests in the specified GitHub repository and merges
each one using a merge commit. The head branch is deleted after merging.
Pull requests that cannot be merged remain open.

.PARAMETER User
The GitHub username or organization that owns the repository.

.PARAMETER Repository
The name of the GitHub repository.

.EXAMPLE
.\Close-PullRequest.ps1 -User "octocat" -Repository "hello-world"

Lists and merges the open pull requests in octocat/hello-world.

.NOTES
Requires GitHub CLI (gh) to be installed and authenticated. Pull requests
are processed sequentially.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory)]
    [string]$User,

    [Parameter(Mandatory)]
    [string]$Repository
)

$userRepo = "$User/$Repository"

@(gh pr list -R $userRepo --json number) | ConvertFrom-Json | ForEach-Object {
    gh pr merge $_.number -R $userRepo -m -d
}