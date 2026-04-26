package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"net/http"

	muxpkg "github.com/gorilla/mux"

	libStore "exe/storage"
	"exe/structs"
)

func main() {

	mux := muxpkg.NewRouter()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		request, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Unable to read request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var payload structs.Payload

		if err := json.Unmarshal(request, &payload); err != nil {
			http.Error(w, "Unable to unmarshal JSON", http.StatusBadRequest)
			return
		}

		libStore.LessonsStorage.Store(payload)

		fmt.Printf("%v", string(request))

	}).Methods("POST")

	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		vars := muxpkg.Vars(r)
		id := vars["page"]

		page, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			http.Error(w, "Invalid page number", http.StatusBadRequest)
			return
		}

		data, err := json.Marshal(libStore.LessonsStorage.GetAll(page))
		if err != nil {
			http.Error(w, "Unable to marshal JSON", http.StatusInternalServerError)
			return
		}
		w.Write(data)
	}).Methods("GET")

	http.ListenAndServe(":8080", mux)
}
