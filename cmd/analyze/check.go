package main

import (
	"archive/zip"
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"path"
	"strings"
)

func hasMain(data []byte) bool {
	file, err := parser.ParseFile(token.NewFileSet(), "source.go", data, parser.SkipObjectResolution)
	if err != nil || file.Name.Name != "main" {
		return false
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "main" || fn.Recv != nil || fn.Body == nil {
			continue
		}
		signature := fn.Type
		if signature.Params.NumFields() == 0 && signature.Results.NumFields() == 0 && signature.TypeParams.NumFields() == 0 {
			return true
		}
	}
	return false
}

func check(name string, data []byte) (bool, string) {
	if len(data) == 0 {
		return false, "Файл пуст."
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".go":
		if strings.HasSuffix(name, "_test.go") {
			return false, "Тестовый файл не может служить точкой входа программы."
		}
		if hasMain(data) {
			return true, "Найден синтаксически корректный файл с package main и func main()."
		}
		return false, "Ожидался корректный Go-файл с точкой входа func main()."
	case ".zip":
		return checkZIP(data)
	default:
		return false, "Поддерживаются отдельный файл .go и проект в .zip."
	}
}

func checkZIP(data []byte) (bool, string) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false, "Не удалось прочитать ZIP."
	}
	if len(archive.File) > 500 {
		return false, "В архиве больше 500 записей."
	}
	modules := map[string]bool{}
	var entries []string
	remaining := int64(8 << 20)
	for _, f := range archive.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := path.Clean(f.Name)
		if path.IsAbs(name) || name == ".." || strings.HasPrefix(name, "../") {
			return false, "Недопустимый путь в архиве."
		}
		if path.Base(name) == "go.mod" && f.UncompressedSize64 > 0 {
			modules[path.Dir(name)] = true
		}
		if path.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return false, "Go-файлы в архиве превышают 8 МиБ."
		}
		rc, err := f.Open()
		if err != nil {
			return false, "Не удалось открыть Go-файл в архиве."
		}
		src, err := io.ReadAll(io.LimitReader(rc, remaining+1))
		rc.Close()
		if err != nil || int64(len(src)) > remaining {
			return false, "Не удалось прочитать содержимое архива."
		}
		remaining -= int64(len(src))
		if hasMain(src) {
			entries = append(entries, path.Dir(name))
		}
	}
	for _, dir := range entries {
		for {
			if modules[dir] {
				return true, "Найдены go.mod и точка входа func main() внутри модуля."
			}
			if dir == "." {
				break
			}
			dir = path.Dir(dir)
		}
	}
	return false, "Для проекта нужны непустой go.mod и файл с func main() в его каталоге или ниже."
}
