package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"vyshbuild/internal/build"
)

type gateway struct{ dir, store, analyze string }

func main() {
	g := gateway{
		dir:     build.Env("DATA_DIR", "data/gateway"),
		store:   build.Env("STORE_URL", "http://localhost:8081"),
		analyze: build.Env("ANALYZE_URL", "http://localhost:8082"),
	}
	if err := os.MkdirAll(g.dir, 0755); err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", g.submit)
	mux.HandleFunc("POST /submissions/{id}/retry", g.retry)
	mux.HandleFunc("GET /reports/{id}", g.report)
	mux.HandleFunc("GET /reports/{id}/view", g.report)
	mux.HandleFunc("GET /assignments/{assignment}/reports", g.summary)
	log.Fatal(http.ListenAndServe(build.Env("ADDR", ":8080"), mux))
}

func (g gateway) submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, build.MaxFile+65536)
	if err := r.ParseMultipartForm(build.MaxFile + 65536); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			build.Error(w, 413, "Запрос слишком большой")
			return
		}
		build.Error(w, 400, "Ожидалась форма multipart/form-data")
		return
	}
	defer r.MultipartForm.RemoveAll()
	student := strings.TrimSpace(r.FormValue("student"))
	assignment := strings.TrimSpace(r.FormValue("assignment"))
	file, header, err := r.FormFile("file")
	if err != nil {
		build.Error(w, 400, "Нужно приложить файл")
		return
	}
	defer file.Close()
	if student == "" || assignment == "" || len(student) > 256 || len(assignment) > 128 || strings.ContainsAny(assignment, "/\\") || assignment == "." || assignment == ".." {
		build.Error(w, 400, "Проверьте имя студента и код задания")
		return
	}
	if len(header.Filename) > 255 {
		build.Error(w, 400, "Слишком длинное имя файла")
		return
	}
	if header.Size > build.MaxFile {
		build.Error(w, 413, "Файл больше 4 МиБ")
		return
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		build.Error(w, 500, "Не удалось создать ID")
		return
	}
	sub := build.Submission{ID: hex.EncodeToString(raw[:]), Student: student, Assignment: assignment, Filename: header.Filename, Created: time.Now().UTC()}
	resp, err := build.Call(r.Context(), "PUT", g.store+"/artifacts/"+sub.ID, file)
	if err != nil {
		build.Error(w, 503, "Store недоступен. Повторите отправку.")
		return
	}
	resp.Body.Close()
	if resp.StatusCode != 204 {
		build.Error(w, 502, "Store не подтвердил сохранение файла")
		return
	}
	if err := build.SaveJSON(g.dir, sub.ID+".json", sub); err != nil {
		build.Error(w, 500, "Не удалось записать сдачу")
		return
	}
	g.run(w, r, sub, 201)
}

func (g gateway) retry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !build.ValidID(id) {
		build.Error(w, 400, "Некорректный ID")
		return
	}
	var sub build.Submission
	err := build.ReadJSON(g.dir, id+".json", &sub)
	if os.IsNotExist(err) {
		build.Error(w, 404, "Сдача не найдена")
		return
	}
	if err != nil {
		build.Error(w, 500, "Не удалось прочитать сдачу")
		return
	}
	g.run(w, r, sub, 200)
}

func (g gateway) run(w http.ResponseWriter, r *http.Request, sub build.Submission, code int) {
	data, _ := json.Marshal(sub)
	resp, err := build.Call(r.Context(), "POST", g.analyze+"/reports", bytes.NewReader(data))
	message := "Analyze недоступен"
	status := 503
	if err == nil {
		defer resp.Body.Close()
		var report build.Report
		if resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&report) == nil {
			build.JSON(w, code, report)
			return
		}
		status = 502
		message = "Analyze не вернул отчёт"
		var detail struct{ Error string }
		if json.NewDecoder(resp.Body).Decode(&detail) == nil && detail.Error != "" {
			message = detail.Error
		}
		if resp.StatusCode == 503 {
			status = 503
		}
	}
	build.JSON(w, status, map[string]string{"id": sub.ID, "error": message + ". Сдача сохранена.", "retry": fmt.Sprintf("/submissions/%s/retry", sub.ID)})
}
