package server

import (
	"bufio"
	"fmt"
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

func HandleClient(conn net.Conn) {
	defer conn.Close()
	defer RemoveClients(conn)

	_, err := conn.Write([]byte(welcomeMessage))
	if err != nil {
		fmt.Printf("Failed to send welcome message: %v\n", err)
		return
	}

	reader := bufio.NewReader(conn)
	var name string
	for {
		_, err := conn.Write([]byte("[ENTER YOUR NAME]: "))
		if err != nil {
			fmt.Printf("Failed to send name prompt: %v\n", err)
			return
		}
		name, err = reader.ReadString('\n')
		if err != nil {
			fmt.Printf("Failed to read client name: %v\n", err)
			return
		}
		name = strings.TrimSpace(name)
		if name != "" {
			break
		}
		_, err = conn.Write([]byte("Name cannot be empty. Please try again\n"))
		if err != nil {
			fmt.Printf("Failed to send validation message: %v\n", err)
			return
		}
	}
	fmt.Printf("%s has joined the chat\n", name)

	for {
		_, err := reader.ReadString('\n')
		if err != nil {
			return
		}

	}

}
