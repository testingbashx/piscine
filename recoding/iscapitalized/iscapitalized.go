package main

func IsCapitalized(s string) bool {
	if len(s) == 0 {
		return false
	}

	start := true // Start of each word, true if we are currently there

	for _, c := range s { // Loop through each word in the string
		if start { // If we are on the start of each word
			if c >= 'a' && c <= 'z' { // and if the word islowercase
				return false // return false
			}
			start = false // then offset the start of word
		}

		if c == ' ' { // immedaitely check for whitespaces(emypty space)
			start = true // If you see one, that begin another start word
		}
	}

	return true // Then return true
}
