// Lab 7: Implement a SQLite video metadata service

package web

import (
	"database/sql"
	"errors"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"os"
	"time"
)

type SQLiteVideoMetadataService struct {
	db                     *sql.DB
	MetaDataServiceType    string
	MetaDataServiceOptions string
}

func openDb(dbPath string) *sql.DB {
	_, err := os.Stat(dbPath)
	dbExists := !errors.Is(err, os.ErrNotExist)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Println("Failed to open database:", err)
	}

	if !dbExists {
		createTableCommand := `
			CREATE TABLE videos (
			    id TEXT PRIMARY KEY,
			    uploadTime TEXT NOT NULL
			);		
		`
		_, err = db.Exec(createTableCommand)
		if err != nil {
			db.Close()
			log.Println("Failed to create table:", err)
		} else {
			log.Println("Successfully created video database and table")
		}
	}

	return db
}

func (S *SQLiteVideoMetadataService) Read(id string) (*VideoMetadata, error) {
	S.db = openDb(S.MetaDataServiceOptions)
	defer S.db.Close()

	videoRead, err := S.db.Query("SELECT id, uploadTime FROM videos WHERE id = ?", id)
	defer videoRead.Close()

	var video VideoMetadata
	var uploadTime string

	for videoRead.Next() {
		err = videoRead.Scan(&video.Id, &uploadTime)
		video.UploadedAt, err = time.Parse("2006-01-02 15:04:05", uploadTime)
	}
	return &video, err
}

func (S *SQLiteVideoMetadataService) List() ([]VideoMetadata, error) {
	S.db = openDb(S.MetaDataServiceOptions)
	defer S.db.Close()

	var videoList []VideoMetadata
	videos, err := S.db.Query("SELECT id, uploadTime FROM videos")
	defer videos.Close()

	for videos.Next() {
		var video VideoMetadata
		var uploadTime string
		err = videos.Scan(&video.Id, &uploadTime)
		video.UploadedAt, err = time.Parse("2006-01-02 15:04:05", uploadTime)
		videoList = append(videoList, video)
	}

	return videoList, err
}

func (S *SQLiteVideoMetadataService) Create(videoId string, uploadedAt time.Time) error {
	S.db = openDb(S.MetaDataServiceOptions)
	defer S.db.Close()

	uploadTime := uploadedAt.Format("2006-01-02 15:04:05")
	_, err := S.db.Exec(`INSERT INTO videos (id, uploadTime) VALUES (?, ?)`, videoId, uploadTime)
	if err != nil {
		log.Println("Failed to create video metadata:", err)
	}
	return err
}

// Uncomment the following line to ensure SQLiteVideoMetadataService implements VideoMetadataService
var _ VideoMetadataService = (*SQLiteVideoMetadataService)(nil)
