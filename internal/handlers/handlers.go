package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// RootHandler обрабатывает запрос к корневому эндпоинту "/"
func RootHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает запрос к эндпоинту "/upload"
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// закрываем файл после окончания работы
	defer file.Close()

	// читаем все данные из загруженного файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// передаем данные файла в функцию автоопределения
	dat := string(data)
	result, err := service.Translator(dat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	// получаем расширение исходного файла
	ext := filepath.Ext(header.Filename)

	// создаем имя нового файла
	filename := time.Now().UTC().Format("20060102150405") + ext

	// создаем новый локальный файл с этим именем
	outFile, err := os.Create(filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// закрываем файл после записи
	defer outFile.Close()

	// записываем результат конвертации в файл
	_, err = outFile.WriteString(result)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// отправляем результат конвертации пользователю
	_, err = w.Write([]byte(result))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
