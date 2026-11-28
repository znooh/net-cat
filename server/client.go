package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
)

const welcomeMessage = "Welcome to TCP-Chat!\n" +
	"         _nnnn_\n" +
	"        dGGGGMMb\n" +
	"       @p~qp~~qMb\n" +
	"       M|@||@) M|\n" +
	"       @,----.JM|\n" +
	"      JS^\\__/  qKL\n" +
	"     dZP        qKRb\n" +
	"    dZP          qKKb\n" +
	"   fZP            SMMb\n" +
	"   HZM            MMMM\n" +
	"   FqM            MMMM\n" +
	" __| \".        |\\dS\"qML\n" +
	" |    `.       | `' \\Zq\n" +
	"_)      \\.___.,|     .'\n" +
	"\\____   )MMMMMP|   .'\n" +
	"     `-'       `--'\n"

func SendWelcomeMessage(conn net.Conn) error {
	_, err := conn.Write([]byte(welcomeMessage))
	if err != nil {
		return fmt.Errorf("failed to send welcome message: %w", err)
	}
	return nil
}
func ReadClientName(conn net.Conn, reader *bufio.Reader) (string, error) {
	for {
		_, err := conn.Write([]byte("[ENTER YOUR NAME]: "))
		if err != nil {
			return "", fmt.Errorf("failed to send name prompt: %w", err)
		}

		name, err := reader.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("failed to read client name: %w", err)
		}

		name = strings.TrimSpace(name)

		if name != "" {
			return name, nil
		}

		_, err = conn.Write([]byte("Name cannot be empty. Please try again\n"))
		if err != nil {
			return "", fmt.Errorf("failed to send validation message: %w", err)
		}
	}
}

func HandleMessages(conn net.Conn, reader *bufio.Reader, name string) error {
	// the first prompt is sent by JoinChat, later ones by ProcessMessage
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("failed to read message: %w", err)
		}

		message = strings.TrimSpace(message)

		err = ProcessMessage(conn, name, message)
		if err != nil {
			return fmt.Errorf("failed to send prompt: %w", err)
		}
	}
}

func HandleClient(conn net.Conn) {
	defer conn.Close()
	defer RemoveClients(conn)

	err := SendWelcomeMessage(conn)
	if err != nil {
		fmt.Println(err)
		return
	}

	reader := bufio.NewReader(conn)

	name, err := ReadClientName(conn, reader)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = JoinChat(conn, name)
	if err != nil {
		fmt.Println(err)
		return
	}

	defer LeaveChat(conn, name)

	fmt.Printf("%s has joined the chat\n", name)

	err = HandleMessages(conn, reader, name)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Printf("%s has disconnected\n", name)
}