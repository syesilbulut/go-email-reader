package archiver

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"time"

	"go-email-reader/internal/mailer"
)

// Archiver manages the creation of directories and storage of email data.
type Archiver struct {
	rootPath string
}

// NewArchiver creates a new archiver instance pointing to the storage root.
func NewArchiver(rootPath string) *Archiver {
	return &Archiver{rootPath: rootPath}
}

// ArchiveEmail organizes and saves the email content and attachments.
func (a *Archiver) ArchiveEmail(msg mailer.Message) error {
	// --- 2. Folder Hierarchy Setup: sender/yyyymmddhhss-subject/ ---
	
	// Use Sender's domain/name for the primary folder (sender part)
	senderDir := filepath.Join(a.rootPath, msg.Sender) 
	
	// Create timestamp and sanitized subject for the email folder name
	timestamp := msg.Timestamp.Format("20060102150405") // yyyymmddhhss
	sanitizedSubject := sanitizeFileName(msg.Subject)
	
	// Final email folder: sender/yyyymmddhhss-subject/
	emailFolderName := fmt.Sprintf("%s-%s", timestamp, sanitizedSubject)
	emailPath := filepath.Join(senderDir, emailFolderName)

	// Ensure the full directory path exists
	if err := os.MkdirAll(emailPath, 0755); err != nil {
		return fmt.Errorf("failed to create email directory: %w", err)
	}

	// --- 3. Email Body Storage ---
	bodyFilePath := filepath.Join(emailPath, "body.txt")
	if err := ioutil.WriteFile(bodyFilePath, []byte(msg.Body), 0644); err != nil {
		return fmt.Errorf("failed to save body file: %w", err)
	}

	// --- 4. Attachment Handling ---
	attachmentsPath := filepath.Join(emailPath, "attachments")
	if err := os.MkdirAll(attachmentsPath, 0755); err != nil {
		return fmt.Errorf("failed to create attachments directory: %w", err)
	}

	for _, attachment := range msg.Attachments {
		// Save attachment using filename and keeping it under the email's attachment subfolder
		attachmentFilePath := filepath.Join(attachmentsPath, attachment.Name)
		if err := ioutil.WriteFile(attachmentFilePath, attachment.Data, 0644); err != nil {
			return fmt.Errorf("failed to save attachment %s: %w", attachment.Name, err)
		}
	}

	return nil
}

// sanitizeFileName converts a string into a filesystem-safe filename.
func sanitizeFileName(s string) string {
	s = filepath.Base(s) // Take the base name (if URL-encoded, etc.)
	// Replace illegal characters with underscore or hyphen
	var sanitized string
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' {
			sanitized += string(r)
		} else {
			sanitized += "_"
		}
	}
	return sanitized
}