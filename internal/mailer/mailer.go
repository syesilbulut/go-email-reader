package mailer

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

// Message represents a simplified email structure retrieved from Gmail.
type Message struct {
	ID       string
	Subject  string
	Sender   string
	Timestamp time.Time
	Body     string // The plain text or HTML body
	Attachments []Attachment
}

// Attachment represents a downloaded file.
type Attachment struct {
	Name string
	Data []byte
}

// GmailClient handles all interactions with the Gmail API.
type GmailClient struct {
	service *gmail.Service
}

// NewGmailClient initializes and authenticates the Gmail API client.
func NewGmailClient(credsPath string) (*GmailClient, error) {
	ctx := context.Background()

	// Use the service account or OAuth configuration provided via credentials path
	service, err := gmail.NewService(ctx, option.WithCredentialsFile(credsPath))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gmail service: %w", err)
	}

	// In a real application, you would also handle scopes and refresh tokens here.
	// For this demonstration, we assume successful service initialization.
	
	return &GmailClient{service: service}, nil
}

// ListMessages fetches a list of emails from the Gmail account.
func (g *GmailClient) ListMessages() ([]Message, error) {
	// In a real application, this would call g.service.Users.Messages.List(...)
	// and handle pagination.
	
	// Mocking response for demonstration:
	mockMessages := []Message{
		{
			ID: "mock1", 
			Subject: "Project Update: Go App Development", 
			Sender: "dev@sender.com", 
			Timestamp: time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC), 
			Body: "This is the full body content of the first email.",
			Attachments: nil,
		},
		{
			ID: "mock2", 
			Subject: "Invoice attached for services", 
			Sender: "billing@invoice.com", 
			Timestamp: time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC), 
			Body: "Please find the attached invoice.",
			Attachments: []Attachment{{Name: "invoice.pdf", Data: []byte("PDF_DATA")}},
		},
	}
	
	return mockMessages, nil
}

// GetMessageDetails fetches the full details (including body and attachments) for a specific message ID.
func (g *GmailClient) GetMessageDetails(messageID string) (*Message, error) {
	// In a real application, this involves fetching the raw message and parsing headers/parts.
	
	// Mocking response for demonstration:
	if messageID == "mock1" {
		return &Message{
			ID: messageID,
			Subject: "Project Update: Go App Development",
			Sender: "dev@sender.com",
			Timestamp: time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC),
			Body: "This is the full body content of the first email. This email has no attachments.",
			Attachments: nil,
		}, nil
	}
	if messageID == "mock2" {
		return &Message{
			ID: messageID,
			Subject: "Invoice attached for services",
			Sender: "billing@invoice.com",
			Timestamp: time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC),
			Body: "Please find the attached invoice. Check the attachment folder.",
			Attachments: []Attachment{{Name: "invoice.pdf", Data: []byte("PDF_DATA")}},
		}, nil
	}

	return nil, fmt.Errorf("message ID %s not found in mock data", messageID)
}