package main

import (
	"fmt"
	"strconv"
	"strings"
)

func prepareResponse(elements []string) ([]byte, error) {
	switch elements[0] {
	case "PING":
		return []byte("+PONG\r\n"), nil
	case "ECHO":
		return []byte(elements[1]), nil
	default:
		return nil, fmt.Errorf("unknown command")
	}
}

func parseResp(req []byte) ([]string, error) {
	tokens := []string{}

	buf := []byte{}
	for i := range req {
		if req[i] == '\r' {
			continue
		}
		if req[i] == '\n' {
			if len(buf) > 0 {
				tokens = append(tokens, string(buf))
				buf = []byte{}
			}
			continue
		}
		buf = append(buf, req[i])
	}

	if len(tokens) == 0 {
		return []string{}, fmt.Errorf("failed to parse RESP: expected to have atleast one tokens")
	}

	numElements, err := strconv.ParseInt(strings.Replace(tokens[0], "*", "", 0), 10, 8)
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse RESP: failed to parse element count")
	}

	elements := []string{}

	cursor := 1
	for _ = range numElements {
		if cursor > len(tokens) {
			return []string{}, fmt.Errorf("failed to parse RESP: token stream ended prematurely")
		}

		// bulk string indicator
		if strings.Contains(tokens[cursor], "$") {
			lenBulkStr, err := strconv.ParseInt(tokens[cursor][1:], 10, 8)
			if err != nil {
				return []string{}, fmt.Errorf("failed to parse RESP: token %s was not able to be converted to int", tokens[cursor][1:])
			}

			cursor += 1
			if len(tokens[cursor]) != int(lenBulkStr) {
				return []string{}, fmt.Errorf("failed to parse RESP: token %s did not have expected len: %d", tokens[cursor], lenBulkStr)
			}
			elements = append(elements, tokens[cursor])
			cursor += 1
		} else {
			return []string{}, fmt.Errorf("failed to parse RESP: token was not a bulk string indicator and only bulk strings are supported")
		}
	}

	return elements, nil
}
