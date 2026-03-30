# Golang To-Do API

Simple REST API menggunakan Golang (tanpa database)

## 🚀 Fitur

- GET /todos → ambil semua data
- POST /todos → tambah data

## 🛠️ Tech

- Golang
- net/http
- JSON

## ▶️ Cara Menjalankan

1. Clone repo ini
2. Masuk ke folder project
3. Jalankan:

go run main.go

4. Buka di browser:
   http://localhost:8080/todos

## 🧪 Testing

Gunakan Postman:

- GET /todos
- POST /todos

Contoh body:
{
"task": "Belajar Golang",
"done": false
}

## 📌 Catatan

Data masih disimpan di memory (akan hilang saat server mati)

## 👨‍💻 Author

Diska Afiansyah Iqbal
