package main

import (
	"fmt"
	"net/http"
	"os"
)

// Структура для данных пользователя
type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func showPage(w http.ResponseWriter, r *http.Request, templatePath string) {
	data, err := os.ReadFile(templatePath)
	if err != nil {
		http.Error(w, "Страница не найдена", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	w.Write(data)
}

func main() {
	// Обработчик для корневого пути
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		showPage(w, r, "templates/welcome.html")
	})

	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		showPage(w, r, "templates/login.html")
	})

	http.HandleFunc("/registration", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			showPage(w, r, "templates/registration.html")
		} else if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Ошибка parsing формы", http.StatusBadRequest)
				return
			}
			username := r.FormValue("username")
			password := r.FormValue("password")

			if username == "" || password == "" {
				http.Error(w, "Имя пользователя и пароль обязательны", http.StatusBadRequest)
				return
			}

			user := User{
				Username: username,
				Password: password, // В реальном приложении хэшируйте пароль!
			}

			// Здесь можно добавить логику сохранения в базу данных
			fmt.Printf("Получены данные: %+v\n", user)

			// Отправляем ответ
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `{"status": "success", "message": "Данные получены", "username": "%s"}`, username)

		} else {
			http.Error(w, "Не найдено", http.StatusBadRequest)
		}
	})

	http.HandleFunc("/welcome2", func(w http.ResponseWriter, r *http.Request) {
		showPage(w, r, "templates/main.html")
	})

	// Обработчик для статических файлов (CSS, JS, изображения)
	http.Handle("/static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("static"))))

	http.ListenAndServe(":8090", nil)

}
