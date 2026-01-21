package main

func addEmailsToQueue(emails []string) chan string {
	// ?
	chn := make(chan string, len(emails))
	for _, email := range emails {
		chn <- email
	}
	return chn
}
