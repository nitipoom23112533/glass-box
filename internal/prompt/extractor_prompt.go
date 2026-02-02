package prompt

import "fmt"

func BuildExtractorPrompt(message string) string {
	return fmt.Sprintf("Extract signals from: %s", message)
}
