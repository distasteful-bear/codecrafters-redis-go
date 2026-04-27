package main

import (
	"fmt"
	"net"
	"os"
)

func handleConnection(conn net.Conn, valueStore map[string]string) {
	defer conn.Close()
	defer saveValueStore(valueStore)
	// multiple requests within a single connection need to be supported
	for {
		req := make([]byte, 248)
		n, err := conn.Read(req)
		if err != nil && err.Error() != "EOF" {
			fmt.Println("Error reading request: ", err.Error())
			os.Exit(1)
		}
		if err.Error() != "EOF" || n == 0 {
			break
		}

		elements, err := parseRespElements(req[:n])
		if err != nil {
			fmt.Println("Error parsing RESP: ", err.Error())
			break
		}

		res, err := processRequest(elements, valueStore)
		if err != nil {
			fmt.Println("Error preparing response: ", err.Error())
			break
		}

		_, err = conn.Write(res)
		if err != nil {
			fmt.Println("Error writing response: ", err.Error())
			break
		}
	}
}

func processRequest(elements []string, valueStore map[string]string) ([]byte, error) {
	switch elements[0] {
	case "PING":
		return packageSimpleString("PONG"), nil
	case "ECHO":
		return packageBulkString(elements[1]), nil
	case "SET":
		return storeValue(elements, valueStore)
	case "GET":
		return getValue(elements, valueStore)
	default:
		return nil, fmt.Errorf("unknown command")
	}
}
