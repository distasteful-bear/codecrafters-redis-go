package main

import (
	"fmt"
	"os"
	"strings"
)

func loadValueStore(valueStore map[string]string) error {
	f, err := os.OpenFile("db.txt", os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return fmt.Errorf("could not open or create db.txt - %s", err.Error())
	}
	defer f.Close()

	stats, err := f.Stat()
	if err != nil {
		return fmt.Errorf("failed to read the size of db.txt - %s", err.Error())
	}
	size := stats.Size()
	if size > 25e6 {
		return fmt.Errorf("db.txt cannot be opened because it is more than 25MB - this is a testing limit")
	}

	data := make([]byte, size)
	f.Read(data)
	dataStr := string(data)

	if len(dataStr) == 0 {
		return nil
	}

	lines := strings.Split(dataStr, "\n")

	for i := range lines {
		segments := strings.SplitN(lines[i], ":", 1)
		if len(segments) != 2 {
			return fmt.Errorf("could not parse db.txt - line %d could is missing ':' seperator")
		}
		valueStore[segments[0]] = segments[1]
	}
	return nil
}

func saveValueStore(valueStore map[string]string) error {
	out := []byte{}

	for key := range valueStore {
		out = fmt.Appendf(out, "%s:%s\n", key, valueStore[key])
	}
	err := os.WriteFile("db.txt", out, 0644)
	if err != nil {
		return fmt.Errorf("failed to save db.txt - %s", err.Error())
	}

	return nil
}

func storeValue(elements []string, valueStore map[string]string) ([]byte, error) {
	if len(elements) != 3 {
		fmt.Println("SET operation did not contain 3 elements")
		return packageSimpleString("NOT OK"), nil
	}
	valueStore[elements[1]] = elements[2]
	return packageSimpleString("OK"), nil
}

func getValue(elements []string, valueStore map[string]string) ([]byte, error) {
	if len(elements) != 2 {
		fmt.Println("GET operation did not contain 2 elements")
		return packageSimpleString("NOT OK"), nil
	}
	value, ok := valueStore[elements[1]]
	if !ok {
		return packageBulkString(""), nil
	}
	return packageBulkString(value), nil
}
