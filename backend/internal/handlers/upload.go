package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sovereign-copilot/backend/internal/agents"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var globalActiveFile string

func HandleUpload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	filePath := filepath.Join(uploadDir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), file.Filename))
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	globalActiveFile = filePath

	c.JSON(http.StatusOK, gin.H{
		"message":   "File uploaded successfully. Analysis pipeline triggered.",
		"file_path": filePath,
	})
}

func HandleStream(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	if globalActiveFile == "" {
		fmt.Fprintf(c.Writer, "event: system_update\ndata: Awaiting source file deployment...\n\n")
		c.Writer.Flush()
		return
	}

	eventChan := make(chan string, 10)

	go func() {
		_, _ = agents.RunWorkflow(globalActiveFile, eventChan)
		close(eventChan)
	}()

	for event := range eventChan {
		if event == "scribe_start" {
			fmt.Fprintf(c.Writer, "event: system_update\ndata: Scribe Agent extracting structural metadata...\n\n")
		} else if strings.HasPrefix(event, "scribe_data:") {
			data := strings.TrimPrefix(event, "scribe_data:")
			formattedData := strings.ReplaceAll(data, "\n", "\ndata: ")
			fmt.Fprintf(c.Writer, "event: scribe_update\ndata: %s\n\n", formattedData)
		} else if event == "specialist_start" {
			fmt.Fprintf(c.Writer, "event: system_update\ndata: Specialist Agent processing therapeutic vectors...\n\n")
		} else if strings.HasPrefix(event, "specialist_data:") {
			data := strings.TrimPrefix(event, "specialist_data:")
			formattedData := strings.ReplaceAll(data, "\n", "\ndata: ")
			fmt.Fprintf(c.Writer, "event: specialist_update\ndata: %s\n\n", formattedData)
		} else if strings.HasPrefix(event, "citations_data:") {
			data := strings.TrimPrefix(event, "citations_data:")
			formattedData := strings.ReplaceAll(data, "\n", "\ndata: ")
			fmt.Fprintf(c.Writer, "event: citations\ndata: %s\n\n", formattedData)
		}
		c.Writer.Flush()
		time.Sleep(1 * time.Second)
	}

	fmt.Fprintf(c.Writer, "event: system_update\ndata: Done\n\n")
	c.Writer.Flush()
	globalActiveFile = ""
}