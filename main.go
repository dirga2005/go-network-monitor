package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

const (
	dbUser     = "root"
	dbPassword = "Mojokerto17-"
	dbHost     = "127.0.0.1"
	dbPort     = "3306"
	dbName     = "monitor_db"
)

func main() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error opening database: ", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Error connecting to database: ", err)
	}

	fmt.Println("✅ Terkoneksi ke database!")
	fmt.Println("🚀 Memulai monitoring setiap 30 detik...")
	fmt.Println("Tekan Ctrl+C untuk berhenti\n")

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	checkAndSave(db)

	for range ticker.C {
		checkAndSave(db)
	}
}

func checkAndSave(db *sql.DB) {
	fmt.Println("--- Pengecekan:", time.Now().Format("15:04:05"), "---")

	startDB := time.Now()
	errDB := db.Ping()
	latencyDB := time.Since(startDB).Milliseconds()

	dbStatus := errDB == nil
	dbErrorMsg := ""
	if errDB != nil {
		dbErrorMsg = errDB.Error()
		fmt.Printf("❌ Database: GAGAL (%d ms) - %v\n", latencyDB, errDB)
	} else {
		fmt.Printf("✅ Database: OK (%d ms)\n", latencyDB)
	}

	startNet := time.Now()
	conn, errNet := net.DialTimeout("tcp", "google.com:80", 5*time.Second)
	latencyNet := time.Since(startNet).Milliseconds()

	internetStatus := errNet == nil
	internetErrorMsg := ""
	if errNet != nil {
		internetErrorMsg = errNet.Error()
		fmt.Printf("❌ Internet: GAGAL (%d ms) - %v\n", latencyNet, errNet)
	} else {
		conn.Close()
		fmt.Printf("✅ Internet: OK (%d ms)\n", latencyNet)
	}

	if dbStatus {
		query := `INSERT INTO network_logs (db_status, internet_status, db_error_msg, internet_error_msg, response_time_ms)
              VALUES (?, ?, ?, ?, ?)`

		_, errSave := db.Exec(query, dbStatus, internetStatus, dbErrorMsg, internetErrorMsg, int(latencyNet))
		if errSave != nil {
			fmt.Printf("⚠️ Gagal menyimpan ke database: %v\n", errSave)
		} else {
			fmt.Println("💾 Data tersimpan ke database")
		}
	} else {
		fmt.Printf("⚠️ Database mati, data tidak bisa disimpan ke DB\n")
		fmt.Printf("   (Seharusnya simpan ke file: DB=%v, Internet=%v, Latency=%dms)\n", dbStatus, internetStatus, latencyNet)
	}

	fmt.Println()
}