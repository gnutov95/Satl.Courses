package main

import (
	cfg "WizitSite/handler"
	"WizitSite/repo"
	_ "WizitSite/repo"
	_ "WizitSyte/manage_bot"
	"database/sql"
	"encoding/json"
	"fmt"
	mail "gopkg.in/gomail.v2"
	"html/template"
	"log"
	"net/http"
	"strings"
)

type SuccessData struct {
	Name       string
	CourseName string
	Phone      string
	Email      string
}
type DB struct {
	db *sql.DB
}
type ContactForm struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func sendEmail(config *cfg.Config, form *ContactForm) error {

	adminMsg := mail.NewMessage()
	adminMsg.SetHeader("From", fmt.Sprintf("%s <%s>", config.SiteName, config.FromEmail))
	adminMsg.SetHeader("To", config.AdminEmail)
	adminMsg.SetHeader("Subject", fmt.Sprintf("Новый вопрос от %s", form.Name))

	adminBody := fmt.Sprintf(`
    <html>
    <head>
        <style>
            body { font-family: 'Segoe UI', sans-serif; background:#f0f2f5; margin:0; padding:0;}
            .container { max-width:600px; margin:30px auto; background:linear-gradient(135deg,#2d2b55,#6c63ff); color:white; border-radius:12px; padding:30px; box-shadow:0 10px 30px rgba(0,0,0,0.1);}
            h1 { font-size:24px; margin-bottom:20px; }
            p { font-size:16px; line-height:1.5; margin:5px 0; }
            .label { font-weight:bold; color:#ffdd57; display:block; margin-top:15px; }
            .button { display:inline-block; margin-top:20px; padding:12px 25px; background:#ff6b9d; color:white; text-decoration:none; border-radius:8px; font-weight:bold; box-shadow:0 4px 15px rgba(0,0,0,0.2);}
        </style>
    </head>
    <body>
        <div class="container">
            <h1>Новый вопрос с сайта %s</h1>
            <p><span class="label">Имя:</span> %s</p>
            <p><span class="label">Email:</span> %s</p>
            <p><span class="label">Сообщение:</span><br>%s</p>
            <a href="mailto:%s" class="button">Ответить пользователю</a>
        </div>
    </body>
    </html>
    `, config.SiteName, form.Name, form.Email, form.Message, form.Email)

	adminMsg.SetBody("text/html", adminBody)

	userMsg := mail.NewMessage()
	userMsg.SetHeader("From", fmt.Sprintf("%s <%s>", config.SiteName, config.FromEmail))
	userMsg.SetHeader("To", form.Email)
	userMsg.SetHeader("Subject", fmt.Sprintf("Ваш вопрос принят - %s", config.SiteName))

	userBody := fmt.Sprintf(`
    <html>
    <head>
        <style>
            body { font-family: 'Segoe UI', sans-serif; background:#f0f2f5; margin:0; padding:0;}
            .container { max-width:600px; margin:30px auto; background:white; color:#2d2b55; border-radius:12px; padding:30px; box-shadow:0 10px 30px rgba(0,0,0,0.1);}
            h1 { font-size:24px; margin-bottom:20px; color:#6c63ff; }
            p { font-size:16px; line-height:1.5; margin:10px 0; }
            .card { background:#f9f9ff; padding:15px 20px; border-radius:10px; margin-top:15px; box-shadow:0 4px 10px rgba(0,0,0,0.05); }
            .button { display:inline-block; margin-top:25px; padding:12px 25px; background:linear-gradient(135deg,#6c63ff,#2d2b55); color:white; text-decoration:none; border-radius:8px; font-weight:bold; box-shadow:0 4px 15px rgba(0,0,0,0.2);}
        </style>
    </head>
    <body>
        <div class="container">
            <h1>Спасибо за ваш вопрос!</h1>
            <p>Привет, %s!</p>
            <p>Мы получили ваш вопрос и скоро ответим на него.</p>
            <div class="card">
                <strong>Ваш вопрос:</strong>
                <p>%s</p>
            </div>
            <a href="%s" class="button">Вернуться на сайт</a>
        </div>
    </body>
    </html>
    `, form.Name, form.Message, "https://satl.courses")

	userMsg.SetBody("text/html", userBody)

	d := mail.NewDialer(
		config.SMTPHost,
		config.SMTPPort,
		config.SMTPUser,
		config.SMTPPassword,
	)

	// Сначала админу
	if err := d.DialAndSend(adminMsg); err != nil {
		return fmt.Errorf("ошибка отправки админу: %w", err)
	}

	// Потом пользователю
	if err := d.DialAndSend(userMsg); err != nil {
		return fmt.Errorf("ошибка отправки пользователю: %w", err)
	}

	return nil
}
func (db *DB) enrollHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	coursename := r.FormValue("course_name")
	fullname := r.FormValue("fullname")
	phone := r.FormValue("phone")
	email := r.FormValue("email")

	err = cfg.UpdateBD(db.db, phone, email, fullname, coursename)

	fmt.Println("Новая заявка:")
	fmt.Println("ФИО:", fullname)
	fmt.Println("Телефон:", phone)
	fmt.Println("Email:", email)
	fmt.Println("Course", coursename)
	data := SuccessData{
		Name:       fullname,
		Phone:      phone,
		Email:      email,
		CourseName: coursename,
	}

	sendSuccessPage(w, data)
}
func sendSuccessPage(w http.ResponseWriter, data SuccessData) {
	// Парсим HTML шаблон
	tmpl, err := template.ParseFiles("static/successOrder.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}

	// Устанавливаем заголовки
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	// Выполняем шаблон с данными
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Ошибка выполнения шаблона", http.StatusInternalServerError)
		return
	}
}
func contactFormHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, `{"error":"Метод не поддерживается"}`, http.StatusMethodNotAllowed)
		return
	}

	var form ContactForm
	if err := json.NewDecoder(r.Body).Decode(&form); err != nil {
		http.Error(w, `{"error":"Неверный JSON"}`, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(form.Name) == "" ||
		strings.TrimSpace(form.Email) == "" ||
		strings.TrimSpace(form.Message) == "" {
		http.Error(w, `{"error":"Все поля обязательны"}`, http.StatusBadRequest)
		return
	}

	config, err := cfg.LoadConfig()
	if err != nil {
		log.Println(err)
		http.Error(w, `{"error":"Ошибка сервера"}`, http.StatusInternalServerError)
		return
	}

	if err := sendEmail(config, &form); err != nil {
		log.Println("SMTP error:", err)
		http.Error(w, `{"error":"Не удалось отправить email"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]any{
		"success": true,
		"message": "Ваш вопрос успешно отправлен. Мы свяжемся с вами по email.",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)
	config, err := cfg.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := repo.StartBD()
	if err != nil {
		log.Fatal(err)
	}
	baseD := DB{db: db}

	bot, err := manage_bot.InitTgBot("")

	http.HandleFunc("/api/contact", contactFormHandler)
	http.HandleFunc("/enroll", baseD.enrollHandler)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	port := cfg.GetEnv("PORT", "8080")

	log.Printf("🚀 %s запущен на http://localhost:%s", config.SiteName, port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}
