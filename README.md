# go-email-reader

A Go application designed to connect to Gmail, download emails, and archive them to a structured local filesystem.

The application organizes emails into folders using the hierarchy:
`sender/yyyymmddhhss-subject/`

Each email's body is saved as `body.txt` within its folder, and attachments are downloaded into a separate `attachments` subdirectory. The entire system is containerized using Docker.
