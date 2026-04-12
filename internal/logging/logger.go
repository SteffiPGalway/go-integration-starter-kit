package logging

import (
	"encoding/json"
	"log"
)

func Log(fields map[string]interface{}) {
	jsonData, err := json.Marshal(fields)
	if err != nil {
		log.Println("failed to marshal log:", err)
		return
	}

	log.Println(string(jsonData))
}
