package main

import (
	"fmt"
	"strconv"
	"strings"
)

func prepareResponse(elements []string) ([]byte, error) {
	switch elements[0] {
	case "PING":
		return packageSimpleString("PONG"), nil
	case "ECHO":
		return packageBulkString(elements[1]), nil
	default:
		return nil, fmt.Errorf("unknown command")
	}
}

func packageSimpleString(s string) []byte {
	return fmt.Appendf(nil, "+%s\r\n", s)
}
func packageBulkString(s string) []byte {
	return fmt.Appendf(nil, "$%d\r\n%s\r\n", len(s), s)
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
		return []string{}, fmt.Errorf("expected to have atleast one tokens")
	}

	numElements, err := strconv.Atoi(strings.Replace(tokens[0], "*", "", 1))
	if err != nil {
		return []string{}, fmt.Errorf("failed to parse element count %s\n", err.Error())
	}

	elements := []string{}

	cursor := 1
	for _ = range numElements {
		if cursor > len(tokens) {
			return []string{}, fmt.Errorf("token stream ended prematurely")
		}

		// bulk string indicator
		if strings.Contains(tokens[cursor], "$") {
			lenBulkStr, err := strconv.ParseInt(tokens[cursor][1:], 10, 8)
			if err != nil {
				return []string{}, fmt.Errorf("token %s was not able to be converted to int", tokens[cursor][1:])
			}

			cursor += 1
			if len(tokens[cursor]) != int(lenBulkStr) {
				return []string{}, fmt.Errorf("token %s did not have expected len: %d", tokens[cursor], lenBulkStr)
			}
			elements = append(elements, tokens[cursor])
			cursor += 1
		} else {
			return []string{}, fmt.Errorf("token was not a bulk string indicator and only bulk strings are supported")
		}
	}

	return elements, nil
}
