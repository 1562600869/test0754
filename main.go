package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

var (
	ValidPetTypes     = []string{"狗", "猫", "其他"}
	ValidServiceTypes = []string{"洗澡", "美毛", "修爪", "全套"}
)

func isValidPetType(petType string) bool {
	for _, t := range ValidPetTypes {
		if t == petType {
			return true
		}
	}
	return false
}

func isValidServiceType(serviceType string) bool {
	for _, t := range ValidServiceTypes {
		if t == serviceType {
			return true
		}
	}
	return false
}

func hasDuplicateAppointment(petID int64, appointmentTime string, excludeID int64) (bool, error) {
	t, err := time.Parse(time.RFC3339, appointmentTime)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05", appointmentTime)
		if err != nil {
			return false, err
		}
	}
	date := t.Format("2006-01-02")

	var count int
	query := `
		SELECT COUNT(*) FROM appointments 
		WHERE pet_id = ? AND DATE(appointment_time) = ? AND status != 'completed'
	`
	args := []interface{}{petID, date}
	if excludeID > 0 {
		query += " AND id != ?"
		args = append(args, excludeID)
	}

	err = db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

type Customer struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"created_at"`
}

type Pet struct {
	ID         int64  `json:"id"`
	CustomerID int64  `json:"customer_id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Breed      string `json:"breed"`
}

type Appointment struct {
	ID          int64  `json:"id"`
	PetID       int64  `json:"pet_id"`
	PetName     string `json:"pet_name"`
	CustomerID  int64  `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	ServiceType string `json:"service_type"`
	AppointmentTime string `json:"appointment_time"`
	Price       int    `json:"price"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type ServiceRecord struct {
	ID             int64  `json:"id"`
	AppointmentID  int64  `json:"appointment_id"`
	PetID          int64  `json:"pet_id"`
	PetName        string `json:"pet_name"`
	CustomerID     int64  `json:"customer_id"`
	CustomerName   string `json:"customer_name"`
	ServiceType    string `json:"service_type"`
	Price          int    `json:"price"`
	CompletedTime  string `json:"completed_time"`
	EmployeeNote   string `json:"employee_note"`
}

type CustomerHistory struct {
	Records    []ServiceRecord `json:"records"`
	TotalSpent int             `json:"total_spent"`
}

func main() {
	port := flag.Int("port", 7200, "server port")
	flag.Parse()

	var err error
	db, err = sql.Open("sqlite3", "./pet_grooming.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDB()

	http.HandleFunc("/api/customers", handleCustomers)
	http.HandleFunc("/api/customers/", handleCustomer)
	http.HandleFunc("/api/pets", handlePets)
	http.HandleFunc("/api/pets/", handlePet)
	http.HandleFunc("/api/appointments", handleAppointments)
	http.HandleFunc("/api/appointments/", handleAppointment)
	http.HandleFunc("/api/appointments/today", handleTodayAppointments)
	http.HandleFunc("/api/services", handleServices)
	http.HandleFunc("/api/services/", handleService)

	fs := http.FileServer(http.Dir("./static"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
		} else {
			fs.ServeHTTP(w, r)
		}
	})

	fmt.Printf("Server starting on port %d...\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}

func initDB() {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS customers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS pets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			customer_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			breed TEXT,
			FOREIGN KEY (customer_id) REFERENCES customers(id)
		)`,
		`CREATE TABLE IF NOT EXISTS appointments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			pet_id INTEGER NOT NULL,
			service_type TEXT NOT NULL,
			appointment_time DATETIME NOT NULL,
			price INTEGER NOT NULL,
			status TEXT DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (pet_id) REFERENCES pets(id)
		)`,
		`CREATE TABLE IF NOT EXISTS service_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			appointment_id INTEGER NOT NULL,
			pet_id INTEGER NOT NULL,
			service_type TEXT NOT NULL,
			price INTEGER NOT NULL,
			completed_time DATETIME DEFAULT CURRENT_TIMESTAMP,
			employee_note TEXT,
			FOREIGN KEY (appointment_id) REFERENCES appointments(id),
			FOREIGN KEY (pet_id) REFERENCES pets(id)
		)`,
	}

	for _, stmt := range statements {
		_, err := db.Exec(stmt)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func handleCustomers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, name, phone, created_at FROM customers ORDER BY created_at DESC")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		customers := []Customer{}
		for rows.Next() {
			var c Customer
			err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.CreatedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			customers = append(customers, c)
		}
		if err = rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, customers)

	case http.MethodPost:
		var c Customer
		err := json.NewDecoder(r.Body).Decode(&c)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		result, err := db.Exec("INSERT INTO customers (name, phone) VALUES (?, ?)", c.Name, c.Phone)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		c.ID, _ = result.LastInsertId()
		respondJSON(w, c)
	}
}

func handleCustomer(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	
	if strings.Contains(path, "/history") {
		pathParts := strings.Split(path, "/")
		if len(pathParts) < 1 {
			http.Error(w, "Invalid URL", http.StatusBadRequest)
			return
		}
		customerID, err := strconv.ParseInt(pathParts[0], 10, 64)
		if err != nil {
			http.Error(w, "Invalid customer ID", http.StatusBadRequest)
			return
		}

		rows, err := db.Query(`
			SELECT sr.id, sr.appointment_id, sr.pet_id, p.name, c.id, c.name,
				   sr.service_type, sr.price, sr.completed_time, sr.employee_note
			FROM service_records sr
			JOIN pets p ON sr.pet_id = p.id
			JOIN customers c ON p.customer_id = c.id
			WHERE c.id = ?
			ORDER BY sr.completed_time DESC
		`, customerID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		records := []ServiceRecord{}
		total := 0
		for rows.Next() {
			var sr ServiceRecord
			err := rows.Scan(&sr.ID, &sr.AppointmentID, &sr.PetID, &sr.PetName, &sr.CustomerID,
				&sr.CustomerName, &sr.ServiceType, &sr.Price, &sr.CompletedTime, &sr.EmployeeNote)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			records = append(records, sr)
			total += sr.Price
		}
		if err = rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		history := CustomerHistory{
			Records:    records,
			TotalSpent: total,
		}
		respondJSON(w, history)
		return
	}

	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var c Customer
		err := json.NewDecoder(r.Body).Decode(&c)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, err = db.Exec("UPDATE customers SET name=?, phone=? WHERE id=?", c.Name, c.Phone, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		c.ID = id
		respondJSON(w, c)

	case http.MethodDelete:
		_, err = db.Exec("DELETE FROM customers WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]string{"status": "deleted"})
	}
}

func handlePets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		customerID := r.URL.Query().Get("customer_id")
		query := `SELECT p.id, p.customer_id, p.name, p.type, p.breed 
			FROM pets p JOIN customers c ON p.customer_id = c.id`
		var rows *sql.Rows
		var err error
		if customerID != "" {
			query += " WHERE p.customer_id=?"
			rows, err = db.Query(query, customerID)
		} else {
			query += " ORDER BY c.name, p.name"
			rows, err = db.Query(query)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		pets := []Pet{}
		for rows.Next() {
			var p Pet
			err := rows.Scan(&p.ID, &p.CustomerID, &p.Name, &p.Type, &p.Breed)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			pets = append(pets, p)
		}
		if err = rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, pets)

	case http.MethodPost:
		var p Pet
		err := json.NewDecoder(r.Body).Decode(&p)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !isValidPetType(p.Type) {
			http.Error(w, fmt.Sprintf("无效的宠物类型，允许的值: %v", ValidPetTypes), http.StatusBadRequest)
			return
		}

		result, err := db.Exec("INSERT INTO pets (customer_id, name, type, breed) VALUES (?, ?, ?, ?)",
			p.CustomerID, p.Name, p.Type, p.Breed)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		p.ID, _ = result.LastInsertId()
		respondJSON(w, p)
	}
}

func handlePet(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/pets/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var p Pet
		err := json.NewDecoder(r.Body).Decode(&p)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !isValidPetType(p.Type) {
			http.Error(w, fmt.Sprintf("无效的宠物类型，允许的值: %v", ValidPetTypes), http.StatusBadRequest)
			return
		}

		_, err = db.Exec("UPDATE pets SET customer_id=?, name=?, type=?, breed=? WHERE id=?",
			p.CustomerID, p.Name, p.Type, p.Breed, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		p.ID = id
		respondJSON(w, p)

	case http.MethodDelete:
		_, err = db.Exec("DELETE FROM pets WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]string{"status": "deleted"})
	}
}

func handleAppointments(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`
			SELECT a.id, a.pet_id, p.name, c.id, c.name, a.service_type, 
				   a.appointment_time, a.price, a.status, a.created_at
			FROM appointments a
			JOIN pets p ON a.pet_id = p.id
			JOIN customers c ON p.customer_id = c.id
			ORDER BY a.appointment_time DESC
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		appointments := []Appointment{}
		for rows.Next() {
			var a Appointment
			err := rows.Scan(&a.ID, &a.PetID, &a.PetName, &a.CustomerID, &a.CustomerName,
				&a.ServiceType, &a.AppointmentTime, &a.Price, &a.Status, &a.CreatedAt)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			appointments = append(appointments, a)
		}
		if err = rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, appointments)

	case http.MethodPost:
		var a Appointment
		err := json.NewDecoder(r.Body).Decode(&a)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !isValidServiceType(a.ServiceType) {
			http.Error(w, fmt.Sprintf("无效的服务类型，允许的值: %v", ValidServiceTypes), http.StatusBadRequest)
			return
		}

		duplicate, err := hasDuplicateAppointment(a.PetID, a.AppointmentTime, 0)
		if err != nil {
			http.Error(w, "检查预约冲突失败: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if duplicate {
			http.Error(w, "该宠物当天已有未完成的预约", http.StatusBadRequest)
			return
		}

		result, err := db.Exec(`
			INSERT INTO appointments (pet_id, service_type, appointment_time, price, status)
			VALUES (?, ?, ?, ?, 'pending')
		`, a.PetID, a.ServiceType, a.AppointmentTime, a.Price)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.ID, _ = result.LastInsertId()
		a.Status = "pending"
		respondJSON(w, a)
	}
}

func handleAppointment(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/appointments/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var a Appointment
		err := json.NewDecoder(r.Body).Decode(&a)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !isValidServiceType(a.ServiceType) {
			http.Error(w, fmt.Sprintf("无效的服务类型，允许的值: %v", ValidServiceTypes), http.StatusBadRequest)
			return
		}

		duplicate, err := hasDuplicateAppointment(a.PetID, a.AppointmentTime, id)
		if err != nil {
			http.Error(w, "检查预约冲突失败: "+err.Error(), http.StatusInternalServerError)
			return
		}
		if duplicate {
			http.Error(w, "该宠物当天已有未完成的预约", http.StatusBadRequest)
			return
		}

		_, err = db.Exec(`
			UPDATE appointments SET pet_id=?, service_type=?, appointment_time=?, price=?
			WHERE id=?
		`, a.PetID, a.ServiceType, a.AppointmentTime, a.Price, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.ID = id
		respondJSON(w, a)

	case http.MethodDelete:
		_, err = db.Exec("DELETE FROM appointments WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]string{"status": "deleted"})
	}
}

func handleTodayAppointments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	today := time.Now().Format("2006-01-02")
	rows, err := db.Query(`
		SELECT a.id, a.pet_id, p.name, c.id, c.name, a.service_type, 
			   a.appointment_time, a.price, a.status, a.created_at
		FROM appointments a
		JOIN pets p ON a.pet_id = p.id
		JOIN customers c ON p.customer_id = c.id
		WHERE DATE(a.appointment_time) = ?
		ORDER BY a.appointment_time ASC
	`, today)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	appointments := []Appointment{}
	for rows.Next() {
		var a Appointment
		err := rows.Scan(&a.ID, &a.PetID, &a.PetName, &a.CustomerID, &a.CustomerName,
			&a.ServiceType, &a.AppointmentTime, &a.Price, &a.Status, &a.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		appointments = append(appointments, a)
	}
	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, appointments)
}

func handleServices(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`
			SELECT sr.id, sr.appointment_id, sr.pet_id, p.name, c.id, c.name,
				   sr.service_type, sr.price, sr.completed_time, sr.employee_note
			FROM service_records sr
			JOIN pets p ON sr.pet_id = p.id
			JOIN customers c ON p.customer_id = c.id
			ORDER BY sr.completed_time DESC
		`)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		records := []ServiceRecord{}
		for rows.Next() {
			var sr ServiceRecord
			err := rows.Scan(&sr.ID, &sr.AppointmentID, &sr.PetID, &sr.PetName, &sr.CustomerID,
				&sr.CustomerName, &sr.ServiceType, &sr.Price, &sr.CompletedTime, &sr.EmployeeNote)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			records = append(records, sr)
		}
		if err = rows.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, records)

	case http.MethodPost:
		var sr ServiceRecord
		err := json.NewDecoder(r.Body).Decode(&sr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !isValidServiceType(sr.ServiceType) {
			http.Error(w, fmt.Sprintf("无效的服务类型，允许的值: %v", ValidServiceTypes), http.StatusBadRequest)
			return
		}

		tx, err := db.Begin()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		result, err := tx.Exec(`
			INSERT INTO service_records (appointment_id, pet_id, service_type, price, completed_time, employee_note)
			VALUES (?, ?, ?, ?, ?, ?)
		`, sr.AppointmentID, sr.PetID, sr.ServiceType, sr.Price, sr.CompletedTime, sr.EmployeeNote)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("UPDATE appointments SET status='completed' WHERE id=?", sr.AppointmentID)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		tx.Commit()
		sr.ID, _ = result.LastInsertId()
		respondJSON(w, sr)
	}
}

func handleService(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/services/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var sr ServiceRecord
		err := json.NewDecoder(r.Body).Decode(&sr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !isValidServiceType(sr.ServiceType) {
			http.Error(w, fmt.Sprintf("无效的服务类型，允许的值: %v", ValidServiceTypes), http.StatusBadRequest)
			return
		}

		_, err = db.Exec(`
			UPDATE service_records SET service_type=?, price=?, completed_time=?, employee_note=?
			WHERE id=?
		`, sr.ServiceType, sr.Price, sr.CompletedTime, sr.EmployeeNote, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		sr.ID = id
		respondJSON(w, sr)

	case http.MethodDelete:
		_, err = db.Exec("DELETE FROM service_records WHERE id=?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respondJSON(w, map[string]string{"status": "deleted"})
	}
}
