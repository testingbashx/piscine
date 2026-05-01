package main

func LastWord(s string) string {
	end := len(s) - 1

	for end >= 0 && s[end] == ' ' {
		end--
	}

	start := end

	for start >= 0 && s[start] != ' ' {
		start--
		
	}

	if end < 0 {
		return "\n"
	}

	return s[start+1:end+1] + "\n"
}
