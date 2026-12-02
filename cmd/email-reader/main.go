package main

import (
	"fmt"
	"log"
	"os"

	"go-email-reader/internal/archiver"
	"go-email-reader/internal/mailer"
)

func main() {
	// --- Configuration ---
	// Ensure these are set via environment variables in the Docker environment
	if os.Getenv("GMAIL_API_CREDS") == "" {
		log.Fatal("GMAIL_API_CREDS environment variable not set. Cannot proceed.")
	}

	// Define root directory for local storage
	archiveDir := "./archives"
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		log.Fatalf("Failed to create archive directory %s: %v", archiveDir, err)
	}

	fmt.Println("--- Email Reader and Archiver Starting ---")

	// Initialize Mailer (requires OAuth setup via environment variables)
	m, err := mailer.NewGmailClient(os.Getenv("GMAIL_API_CREDS"))
	if err != nil {
		log.Fatalf("Failed to create Gmail client: %v", err)
	}

	// Initialize Archiver
	a := archiver.NewArchiver(archiveDir)

	// 1. Fetch messages
	messages, err := m.ListMessages()
	if err != nil {
		log.Fatalf("Failed to list emails from Gmail: %v", err)
	}
	fmt.Printf("Successfully retrieved %d emails.\n", len(messages))

	// 2. Process and archive each email
	for i, msg := range messages {
		fmt.Printf("Processing email %d/%d: Subject: %s\n", i+1, len(messages), msg.Subject)

		// Archive email content and attachments
		err := a.ArchiveEmail(msg)
		if err != nil {
			log.Printf("Error archiving email '%s': %v", msg.Subject, err)
		} else {
			fmt.Printf("   -> Successfully archived email to hierarchy.\n")
		}
	}

	fmt.Println("--- Archiving complete. ---")
}