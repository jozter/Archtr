# Используем образ с Go 1.21
FROM golang:1.21-alpine

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы модулей
COPY go.mod ./
COPY go.sum ./

# Скачиваем зависимости
RUN go mod download

# Копируем исходный код
COPY *.go ./

# Собираем приложение
RUN go build -o main .

# Открываем порт
EXPOSE 8080

# Команда для запуска
CMD ["./main"]