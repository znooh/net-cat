package server

import (
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

var ChatHistory []string
var ActiveClients = make(map[net.Conn]string)
var chatMu sync.Mutex

// Validate the message
func IsValidMessage(message string) bool {
	return strings.TrimSpace(message) != ""
}

// Format the message
func FormatMessage(name string, message string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s][%s]:%s", timestamp, name, message)
}

// Save the formatted message to ChatHistory
func SaveMessage(message string) {
	mu.Lock()
	ChatHistory = append(ChatHistory, message)
	mu.Unlock()
}

// Send the prompt "[time][name]:" to a client
func SendPrompt(conn net.Conn, name string) error {
	return WriteMessage(conn, FormatMessage(name, ""))
}

// Send the message to all active clients except the sender.
func BroadcastMessage(sender net.Conn, message string) {
	mu.Lock()
	recipients := make(map[net.Conn]string)
	for connection, name := range ActiveClients {
		if connection != sender {
			recipients[connection] = name
		}
	}
	mu.Unlock()

	for connection, name := range recipients {
		err := WriteMessage(connection, "\n"+message+"\n"+FormatMessage(name, ""))
		if err != nil {
			fmt.Printf("Failed to send message: %v\n", err)
			// the client's read loop will fail and LeaveChat will clean up
			connection.Close()
		}
	}
}

// Send the chat history to a newly joined client
func SendHistory(conn net.Conn) error {
	mu.Lock()
	history := append([]string(nil), ChatHistory...)
	mu.Unlock()

	for _, message := range history {
		err := WriteMessage(conn, message+"\n")
		if err != nil {
			return fmt.Errorf("failed to send chat history: %w", err)
		}
	}

	return nil
}

// Validate, format, save and broadcast a message, then show the sender a new prompt.
func ProcessMessage(conn net.Conn, name string, message string) error {
	chatMu.Lock()
	defer chatMu.Unlock()

	if IsValidMessage(message) {
		formatted := FormatMessage(name, message)
		SaveMessage(formatted)
		BroadcastMessage(conn, formatted)
	}

	return SendPrompt(conn, name)
}

// Handle a new chat participant
func JoinChat(conn net.Conn, name string) error {
	chatMu.Lock()
	defer chatMu.Unlock()

	// Send previous messages
	err := SendHistory(conn)
	if err != nil {
		return err
	}

	// Register the client
	mu.Lock()
	ActiveClients[conn] = name
	mu.Unlock()

	// Notify the other clients
	BroadcastMessage(conn, name+" has joined our chat...")

	// First prompt for the new client
	return SendPrompt(conn, name)
}

// Handle a departing chat participant
func LeaveChat(conn net.Conn, name string) {
	chatMu.Lock()
	defer chatMu.Unlock()

	// Remove the client from ActiveClients
	mu.Lock()
	delete(ActiveClients, conn)
	mu.Unlock()

	// Notify the remaining clients
	BroadcastMessage(conn, name+" has left our chat...")
}

// Send a message with a write deadline to prevent infinite blocks
func WriteMessage(conn net.Conn, message string) error {
	err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err != nil {
		return err
	}

	_, err = conn.Write([]byte(message))

	return err
}