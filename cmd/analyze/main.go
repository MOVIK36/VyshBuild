package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	"vyshbuild/internal/build"
)

func main() {
	dir := build.Env("DATA_DIR", "data/analyze")
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	store := build.Env("STORE_URL", "http://localhost:8081")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reports", func(w http.ResponseWriter, r *http.Request) {
		var sub build.Submission
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&sub); err != nil || !build.ValidID(sub.ID) || sub.Filename == "" {
			build.Error(w, 400, "Некорректная сдача")
			return
		}
		resp, err := build.Call(r.Context(), "GET", store+"/artifacts/"+sub.ID, nil)
		if err != nil {
			build.Error(w, 503, "Store недоступен при анализе")
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			build.Error(w, 502, "Store не выдал сохранённый файл")
			return
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, build.MaxFile+1))
		if err != nil || len(data) > build.MaxFile {
			build.Error(w, 502, "Ошибка чтения файла из Store")
			return
		}
		success, details := check(sub.Filename, data)
		report := build.Report{Submission: sub, Status: "failed", Success: success, Details: details}
		if success {
			report.Status = "passed"
		}
		if err := build.SaveJSON(dir, sub.ID+".json", report); err != nil {
			build.Error(w, 500, "Не удалось сохранить отчёт")
			return
		}
		build.JSON(w, 200, report)
	})
	mux.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !build.ValidID(id) {
			build.Error(w, 400, "Некорректный ID")
			return
		}
		var report build.Report
		err := build.ReadJSON(dir, id+".json", &report)
		if os.IsNotExist(err) {
			build.Error(w, 404, "Отчёт ещё не создан")
			return
		}
		if err != nil {
			build.Error(w, 500, "Не удалось прочитать отчёт")
			return
		}
		build.JSON(w, 200, report)
	})
	mux.HandleFunc("GET /reports", func(w http.ResponseWriter, r *http.Request) {
		all, err := build.List[build.Report](dir)
		if err != nil {
			build.Error(w, 500, "Не удалось прочитать отчёты")
			return
		}
		items := []build.Report{}
		for _, rep := range all {
			if rep.Assignment == r.URL.Query().Get("assignment") {
				items = append(items, rep)
			}
		}
		build.JSON(w, 200, items)
	})
	log.Fatal(http.ListenAndServe(build.Env("ADDR", ":8082"), mux))
}
