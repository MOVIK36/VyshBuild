package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"vyshbuild/internal/build"
)

func main() {
	dir := build.Env("DATA_DIR", "data/store")
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /artifacts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !build.ValidID(id) {
			build.Error(w, 400, "Некорректный ID")
			return
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, build.MaxFile+1))
		if err != nil {
			build.Error(w, 400, "Не удалось прочитать файл")
			return
		}
		if len(data) > build.MaxFile {
			build.Error(w, 413, "Файл больше 4 МиБ")
			return
		}
		if err := build.Save(dir, id, data); err != nil {
			build.Error(w, 500, "Не удалось сохранить файл")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /artifacts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !build.ValidID(id) {
			build.Error(w, 400, "Некорректный ID")
			return
		}
		data, err := os.ReadFile(filepath.Join(dir, id))
		if os.IsNotExist(err) {
			build.Error(w, 404, "Файл не найден")
			return
		}
		if err != nil {
			build.Error(w, 500, "Не удалось прочитать файл")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(data)
	})
	log.Fatal(http.ListenAndServe(build.Env("ADDR", ":8081"), mux))
}
