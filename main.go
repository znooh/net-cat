package main

import (
	"fmt"
	"log"
	"net-cat/server"
	"os"
)

func main(){
	if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}
	port := "8989"
	var err error

	if len(os.Args) == 2 {
		port , err = server.ValidateInputPort(os.Args[1])
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	err = server.StartTCPserver(port)
	if err != nil {
		log.Fatal(err)
		return
	}

}

