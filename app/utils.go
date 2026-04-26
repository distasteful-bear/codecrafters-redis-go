package main

import (
	"fmt"
	"strings"
)

type command = string // implementation only accepts "PING" and "ECHO" currently

func parseCommandFromRequest(req []byte) (command, error) {
	// multiple pings in one request should be handled
	ping := strings.Contains(string(req), "PING")

	if ping {
		return "PING", nil
	}

	echo := strings.Contains(string(req), "ECHO")
	if echo {
		return "ECHO", nil
	}

	return "", fmt.Errorf("unknown command")
}

func prepareResponseForCommand(command string, req []byte) ([]byte, error) {
	switch command {
	case "PING":
		return []byte("+PONG\r\n"), nil
	case "ECHO":
		return encodeBulkString(req), nil
	default:
		return nil, fmt.Errorf("unknown command")
	}
}

func encodeBulkString(req []byte) []byte {
	// bulk string docs: https://redis.io/docs/latest/develop/reference/protocol-spec/#bulk-strings
	body := strings.Replace(string(req), "*2\r\n$4\r\nECHO\r\n", "", 1)
	trimmed := ""
	for i := range body {
		if body[i] == '\r' || body[i] == '\n' {
			trimmed += string(body[i])
			break
		}
	}
	return fmt.Appendf(nil, "$%d\r\n%s\r\n", len(trimmed), trimmed)
}
