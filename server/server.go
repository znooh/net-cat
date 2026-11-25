package server

import (
	"fmt"
	"net"
	"errors"
	"sync"
	"strings"
)

var mu sync.Mutex
var RegisteredClients []net.Conn

func ValidateInputPort(port string) (string, error) {
	num, err := Atoi(port)
	if err != nil || !(num >= 1024 && num <= 65535){
		return "" , fmt.Errorf("You have enterd invalid port number")
	}
	return port, nil
}

func RemoveClients(conn net.Conn) {
	mu.Lock()
	defer mu.Unlock()
	for i, connection := range RegisteredClients {
		if connection == conn {
			RegisteredClients = append(RegisteredClients[:i], RegisteredClients[i+1:] ...)
			// handle the closing of connection at the deteacting stage
			//conn.Close()
			break
		}
	}
}

func StartTCPserver(port string) error {
	// strat TCP server listener on a port
	address := ":" + port
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("failed to start TCP server: %w", err)
	}

	defer listener.Close()
	fmt.Printf("Listening on the port :%v\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				// this is to return only if the listener is closed
				//return fmt.Errorf("The server is colsed cant connect now: %w", err)
				return nil
			}

			return fmt.Errorf("Unknow error Accept failed: %w", err)
		}

		accepted := false

		// the mutex prevent two goroutines using the same mutex 
		// from simultaneously registering client beyond the limit.

		mu.Lock()
		if len(RegisteredClients) < 10 {
			accepted = true
			fmt.Println("client connected!", conn.RemoteAddr())
			RegisteredClients = append(RegisteredClients, conn)
		} else {
			fmt.Println("Client limit was reached. Try to connect later.")
		}
		mu.Unlock()
		// use bool var to avoid access to shared data the RegesteredClinets
		if !accepted {
			_, err = conn.Write([]byte("server is full. Try again later\n"))
			if err != nil {
				fmt.Printf("failed to send rejection message to rejected client: %v\n", err)
			}
			err = conn.Close()
			if err != nil {
				fmt.Printf("failed to close rejected client connection: %v\n", err)
			}
		} else {
			// pass the conn object to function that handles the clients
			//go HandleCilent(conn)
		}

	}

}

func Atoi(s string) (int, error) {
	s = strings.TrimSpace(s)
	if strings.ReplaceAll(s, " ", "") == "" || s == "" {
		return 0, fmt.Errorf("Invaild port number")
	}
	// check for - or invaled in the first digit
	r := []rune(s)

	if r[0] == '-' {
		return 0, fmt.Errorf("Invalid port number")
	} 

	finalnum := 0
	// convert to int
	for i := 0; i <= len(r)-1; i++ {
		if r[i] < '0' || r[i] > '9' {
			return 0, fmt.Errorf("Invalid port number")
		}
		d := int(r[i] - '0')
		finalnum = finalnum*10 + d
	}

	return finalnum, nil
}
