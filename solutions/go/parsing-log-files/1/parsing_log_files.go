package parsinglogfiles

import (
	"fmt";
	"regexp"
)

func IsValidLine(text string) bool {
	re := regexp.MustCompile(`^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`)

	return re.MatchString(text)
}

func SplitLogLine(text string) []string {
	re := regexp.MustCompile(`<(=|-|~|\*)*>`)

	return re.Split(text, -1)
}

func CountQuotedPasswords(lines []string) int {
	re := regexp.MustCompile(`(?i)"[\s\S]*password[\s\S]*"`)

	count := 0
	for _, line := range lines {
		if re.MatchString(line) {
			count++
		}
	}
	return count
}

func RemoveEndOfLineText(text string) string {
	re := regexp.MustCompile(`end-of-line\d+`)

	return re.ReplaceAllString(text, "")
}

func TagWithUserName(lines []string) []string {
	var formattedLines []string
	
	re := regexp.MustCompile(`User\s+(\S+)`)

	for _, line := range lines {
		if re.MatchString(line) {
			matches := re.FindStringSubmatch(line)
			username := matches[1]

			formattedLines = append(formattedLines, fmt.Sprintf("[USR] %s %s", username, line))
		} else {
			formattedLines = append(formattedLines, line)
		}
	}

	return formattedLines
}
