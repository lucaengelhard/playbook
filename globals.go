package main

import (
	"encoding/json/v2"
	"log"
	"os"
	"path"
)

var State = &Observable[[]Play]{
	Data:        []Play{},
	Subscribers: []*func([]Play){},
}

func update() error {
	plays := []Play{}

	os.MkdirAll("plays", 0755)

	entries, err := os.ReadDir("plays")
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dirPath := path.Join("plays", entry.Name())

		content, err := os.ReadFile(path.Join(dirPath, "content.json"))
		if err != nil {
			log.Println(err)
			continue
		}

		newPlay := Play{}

		err = json.Unmarshal(content, &newPlay)
		if err != nil {
			log.Println(err)
			continue
		}

		plays = append(plays, newPlay)

	}

	State.UpdateValue(plays)
	return nil
}
