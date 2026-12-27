package anagram

import (
	"slices"
	"strings"
)

func Detect(subject string, candidates []string) []string {
	lowSubject := strings.ToLower(subject)
	
	subChars := strings.Split(lowSubject, "")
	slices.Sort(subChars)

	output := []string{}
	
	for _, item := range candidates {
		lowItem := strings.ToLower(item)
		
		if lowSubject == lowItem {
			continue
		}
		
		itemChars := strings.Split(lowItem, "")
		slices.Sort(itemChars)

		if strings.Join(subChars, "") == strings.Join(itemChars, "") {
			output = append(output, item)
		}
	}

	return output
}
