package main

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"vyshbuild/internal/build"
)

//go:embed report.html
var page string
var reportPage = template.Must(template.New("report").Parse(page))

func (g gateway) report(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !build.ValidID(id) {
		build.Error(w, 400, "Некорректный ID")
		return
	}
	resp, err := build.Call(r.Context(), "GET", g.analyze+"/reports/"+id, nil)
	if err != nil {
		build.Error(w, 503, "Analyze недоступен")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		build.Error(w, 404, "Отчёт не найден")
		return
	}
	var rep build.Report
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&rep) != nil {
		build.Error(w, 502, "Не удалось получить отчёт")
		return
	}
	if strings.HasSuffix(r.URL.Path, "/view") {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		reportPage.Execute(w, rep)
		return
	}
	build.JSON(w, 200, rep)
}

type row struct {
	build.Submission
	Status  string `json:"status"`
	Success *bool  `json:"success"`
}
type summary struct {
	Assignment string `json:"assignment"`
	Total      int    `json:"total"`
	Passed     int    `json:"passed"`
	Failed     int    `json:"failed"`
	Pending    int    `json:"pending"`
	Items      []row  `json:"submissions"`
}

func (g gateway) summary(w http.ResponseWriter, r *http.Request) {
	assignment := r.PathValue("assignment")
	all, err := build.List[build.Submission](g.dir)
	if err != nil {
		build.Error(w, 500, "Не удалось прочитать список сдач")
		return
	}
	resp, err := build.Call(r.Context(), "GET", g.analyze+"/reports?assignment="+url.QueryEscape(assignment), nil)
	if err != nil {
		build.Error(w, 503, "Analyze недоступен")
		return
	}
	defer resp.Body.Close()
	var reports []build.Report
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&reports) != nil {
		build.Error(w, 502, "Не удалось прочитать отчёты")
		return
	}
	byID := map[string]build.Report{}
	for _, rep := range reports {
		byID[rep.ID] = rep
	}
	result := summary{Assignment: assignment, Items: []row{}}
	sort.Slice(all, func(i, j int) bool { return all[i].Created.Before(all[j].Created) })
	for _, sub := range all {
		if sub.Assignment != assignment {
			continue
		}
		item := row{Submission: sub, Status: "pending"}
		if rep, ok := byID[sub.ID]; ok {
			item.Status = rep.Status
			item.Success = &rep.Success
			if rep.Success {
				result.Passed++
			} else {
				result.Failed++
			}
		} else {
			result.Pending++
		}
		result.Items = append(result.Items, item)
	}
	result.Total = len(result.Items)
	build.JSON(w, 200, result)
}
