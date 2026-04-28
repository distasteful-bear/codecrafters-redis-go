package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type KeyValueStore = map[string]CacheLine

type CacheLine struct {
	value         string
	expiration    time.Time
	hasExpiration bool
}

func loadValueStore(valueStore KeyValueStore) error {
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

		key := ""
		line := CacheLine{}

		header := segments[0]
		if strings.Contains(header, "@") {
			headerElements := strings.SplitN(header, "@", 1)
			if len(headerElements) != 2 {
				return fmt.Errorf("could not parse db because header for line %d because it contains a semi colon did not contain two elements")
			}
			expiration, err := time.Parse("01/02 03:04:05PM '06 -0700", headerElements[1])
			if err != nil {
				return fmt.Errorf("could not parse db becuase time was invalid on line %d - %s", i, err.Error())
			}
			line.hasExpiration = true
			line.expiration = expiration
			key = headerElements[0]
		} else {
			key = segments[0]
			line.hasExpiration = false
		}
		line.value = segments[1]
		valueStore[key] = line
	}
	return nil
}

func saveValueStore(valueStore KeyValueStore) error {
	out := []byte{}

	for key := range valueStore {
		line := valueStore[key]
		if line.hasExpiration {
			timeStr := line.expiration.Format(time.DateTime)
			out = fmt.Appendf(out, "%s@%s:%s\n", key, timeStr, line.value)
		} else {
			out = fmt.Appendf(out, "%s:%s\n", key, valueStore[key].value)
		}
	}
	err := os.WriteFile("db.txt", out, 0644)
	if err != nil {
		return fmt.Errorf("failed to save db.txt - %s", err.Error())
	}

	return nil
}

func storeValue(elements []string, valueStore KeyValueStore) ([]byte, error) {
	if len(elements) != 3 || len(elements) != 5 {
		fmt.Println("SET operation must contain 3 or 5 elements")
		return packageSimpleString("NOT OK"), nil
	}

	for i := range elements {
		if strings.Contains(elements[i], "@") {
			fmt.Println("SET operation contained and invalid @ character")
			return packageSimpleString("NOT OK"), nil
		}
		if strings.Contains(elements[i], "\n") {
			fmt.Println("SET operation contained and invalid new line character")
			return packageSimpleString("NOT OK"), nil
		}
	}

	line := CacheLine{
		value:         elements[2],
		expiration:    time.Time{},
		hasExpiration: false,
	}

	if len(elements) > 3 {
		line.hasExpiration = true
		durationInt, err := strconv.Atoi(elements[4])
		if err != nil {
			fmt.Printf("failed to parse integer for expiration - %s", err.Error())
			return packageSimpleString("NOT OK"), nil
		}
		switch elements[3] {
		case "PX":
			line.expiration = time.Now().Add(
				time.Millisecond * time.Duration(durationInt))
		case "EX":
			line.expiration = time.Now().Add(
				time.Second * time.Duration(durationInt))
		}
	}

	valueStore[elements[1]] = line
	return packageSimpleString("OK"), nil
}

func getValue(elements []string, valueStore KeyValueStore) ([]byte, error) {
	if len(elements) != 2 {
		fmt.Println("GET operation did not contain 2 elements")
		return packageSimpleString("NOT OK"), nil
	}
	value, ok := valueStore[elements[1]]
	if !ok {
		return packageBulkString(""), nil
	}
	if value.hasExpiration && time.Now().After(value.expiration) {
		delete(valueStore, elements[1])
		return packageBulkString(""), nil
	}
	return packageBulkString(value.value), nil
}

func cleanCache(valueStore KeyValueStore) {
	for key := range valueStore {
		line := valueStore[key]
		if line.hasExpiration && time.Now().After(line.expiration) {
			delete(valueStore, key)
		}
	}
}
