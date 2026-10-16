package config

import (
	"fe/models"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDB membuka koneksi ke PostgreSQL (NeonDB) menggunakan DATABASE_URL dari env
func ConnectDB() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL belum diset di environment")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Gagal ambil koneksi sql.DB: %v", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)

	DB = db
	fmt.Println("Database terhubung")
}

// RunMigrations membuat/menyesuaikan semua tabel otomatis berdasarkan struct model Go.
// Dipanggil sekali setiap kali server start -- aman dijalankan berkali-kali (idempotent),
// AutoMigrate hanya menambah kolom/tabel yang belum ada, tidak menghapus data.
func RunMigrations() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.QuestionBank{},
		&models.Room{},
		&models.RoomQuestion{},
		&models.RoomSegment{},
		&models.SegmentQuestion{},
		&models.RoomParticipant{},
		&models.ParticipantAnswer{},
		// TAMBAHAN BARU:
		&models.TrainingSession{},
		&models.SessionModule{},
		&models.Certificate{},
		&models.AuditLog{},
		// Fitur Presentasi (materi tayang instruktur, terpisah dari alur room):
		&models.Presentation{},
		&models.PresentationSlide{},
	)
	if err != nil {
		log.Fatalf("Gagal migrasi database: %v", err)
	}

	// Update constraint lama agar tidak error saat hapus materi (Room)
	DB.Exec(`
		ALTER TABLE certificates
		DROP CONSTRAINT IF EXISTS fk_certificates_room;
	`)
	DB.Exec(`
		ALTER TABLE certificates
		ADD CONSTRAINT fk_certificates_room
		FOREIGN KEY (room_id) REFERENCES rooms(id)
		ON DELETE SET NULL;
	`)

	// Migrasi data: ubah tipe 'induksi' menjadi 'post-test'
	DB.Exec(`UPDATE rooms SET type = 'post-test' WHERE type = 'induksi'`)

	fmt.Println("Migrasi database selesai")
}
