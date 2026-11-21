package server

import (
	"net"
	"fmt"
	//"log"
	"strconv"
)

func ValidateInputPort(port string) (string, error) {
	num, err := strconv.Atoi(port)
	if err != nil || !(num >= 1024 && num <= 65535){
		return "" , fmt.Errorf("You have enterd invalid port number")
	}
	return port, nil
}

func StartTCPserver(port string) error {
	// strat TCP server listener on a port
	address := ":" + port
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("Cant listene: %w", err)
	}

	defer listener.Close()
	fmt.Printf("Listening on the port :%v\n", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("Cant listene: %w", err)
		}
		fmt.Println("client connected!", conn.RemoteAddr())
		conn.Close()
	}


}