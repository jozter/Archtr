package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

type RequestLog struct {
	ID        int       `json:"id"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Timestamp time.Time `json:"timestamp"`
}

var db *sql.DB

func initDB() {
	// Получаем параметры подключения из переменных окружения
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "default")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	// Пытаемся подключиться к БД (может потребоваться несколько попыток)
	for i := 0; i < 10; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		log.Printf("Попытка подключения к БД %d/10...", i+1)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}

	// Создаем таблицу если её нет
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS requests (
			id SERIAL PRIMARY KEY,
			method TEXT,
			path TEXT,
			timestamp TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}

	log.Println("✅ Успешно подключились к PostgreSQL")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func logRequest(w http.ResponseWriter, r *http.Request) {
	_, err := db.Exec(
		"INSERT INTO requests (method, path, timestamp) VALUES ($1, $2, $3)",
		r.Method, r.URL.Path, time.Now(),
	)
	if err != nil {
		http.Error(w, "Ошибка записи в БД: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "✅ Запрос успешно записан в базу данных")
}

func getRequests(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, method, path, timestamp FROM requests ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Ошибка чтения из БД: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var requests []RequestLog
	for rows.Next() {
		var req RequestLog
		err := rows.Scan(&req.ID, &req.Method, &req.Path, &req.Timestamp)
		if err != nil {
			http.Error(w, "Ошибка обработки данных: "+err.Error(), http.StatusInternalServerError)
			return
		}
		requests = append(requests, req)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(requests)
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	err := db.Ping()
	if err != nil {
		http.Error(w, "БД не доступна", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "✅ Приложение работает, БД подключена")
}

func main() {
	log.Println("🚀 Запуск приложения...")

	initDB()

	// Регистрируем обработчики
	http.HandleFunc("/log", logRequest)
	http.HandleFunc("/requests", getRequests)
	http.HandleFunc("/health", healthCheck)

	// Получаем порт из переменных окружения
	port := getEnv("SERVER_PORT", "8080")

	log.Printf("🌐 Сервер запускается на порту %s", port)
	log.Println("📝 Доступные endpoints:")
	log.Println("   POST /log - записать запрос")
	log.Println("   GET  /requests - получить историю запросов")
	log.Println("   GET  /health - проверить статус приложения")

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
