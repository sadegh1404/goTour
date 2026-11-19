package main

import (
	"errors"
	"fmt"
	"os"
)

func loadConfig(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load config %q: %w", path, err)
	}
	return b, nil
}

func main() {
	path := "missing.yaml"
	conf, err := loadConfig(path)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println(err)
	} else {
		fmt.Printf("loaded %s %v bytes\n", path, len(conf))
	}

}
