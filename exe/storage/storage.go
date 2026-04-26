package storage

import (
	"encoding/json"
	"exe/structs"
	"sync"

	"github.com/google/uuid"
)

type Lessons struct {
	mutex   sync.RWMutex
	Lessons map[string]structs.Payload `json:"lessons"`
}

var LessonsStorage = Lessons{mutex: sync.RWMutex{}, Lessons: make(map[string]structs.Payload)}

func (s *Lessons) Store(payload structs.Payload) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	// Generate a unique key for the lesson using UUID based on the payload
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}

	key := uuid.NewSHA1(uuid.Nil, data).String()
	s.Lessons[key] = payload
}

func (s *Lessons) GetAll(id int64) map[string]interface{} {

	//preserver ordem de inserção, e paginar os resultados

	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if id <= 0 {
		return map[string]interface{}{"data": s.Lessons, "total": len(s.Lessons)}
	}

	start := (id - 1) * 10
	end := id * 10

	if start >= int64(len(s.Lessons)) {
		return map[string]interface{}{"data": []structs.Payload{}, "total": len(s.Lessons)}
	}

	if end > int64(len(s.Lessons)) {
		end = int64(len(s.Lessons))
	}

	lessons := make([]structs.Payload, 0, end-start)
	i := int64(0)
	for _, lesson := range s.Lessons {
		if i >= start && i < end {
			lessons = append(lessons, lesson)
		}
		i++
	}

	return map[string]interface{}{"data": lessons, "total": len(s.Lessons)}
}
