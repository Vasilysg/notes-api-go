package storage

import (
	"api_proj/internal/models"
	"os"
	"strconv"
	"strings"
)

func Load(path string) ([]models.BodyNote, error) {
	data, err := os.ReadFile(path)
	
	if err != nil {
		return nil, err
	}

	var notes []models.BodyNote
	for _, i := range strings.Split(string(data), "\n") {
		if i != "" {
			parts := strings.SplitN(i, "||", 2)
			
			if len(parts) != 2 {
				continue
			}
		
			notes = append(notes, models.BodyNote{ID: parts[0], Content: parts[1]})
		}
	}
	
	return notes, err
}

func Save(path string, arr []models.BodyNote) error {
	notes := []string{}
	for _, n := range arr {
		notes = append(notes, n.ID + "||" + n.Content)
	}
	task := strings.Join(notes, "\n")
	return os.WriteFile(path, []byte(task), 0644)
}

func Edit(arr []models.BodyNote, text string, id int) []models.BodyNote {
	if id < 0 || id >= len(arr) {
		return arr
	}

	arr[id].Content = text
	return arr
}

func Add(arr []models.BodyNote, text string) []models.BodyNote {
	return append(arr, models.BodyNote{ID: strconv.Itoa(len(arr)+1), Content: text})
}

func Del(id int, arr []models.BodyNote) []models.BodyNote {
	if id < 0 || id >= len(arr) {
		return arr
	}

	return append((arr)[:id], (arr)[id+1:]...)
}

func All_Del(arr []models.BodyNote) []models.BodyNote{
	return []models.BodyNote{}
}