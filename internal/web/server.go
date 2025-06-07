// Lab 7: Implement a web server

package web

import (
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type videoMetadata struct {
	Id         string
	EscapedId  string
	UploadTime string
}

type server struct {
	Addr string
	Port int

	metadataService VideoMetadataService
	contentService  VideoContentService

	mux *http.ServeMux
}

func NewServer(
	metadataService VideoMetadataService,
	contentService VideoContentService,
) *server {
	return &server{
		metadataService: metadataService,
		contentService:  contentService,
	}
}

func (s *server) Start(lis net.Listener) error {
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("/upload", s.handleUpload)
	s.mux.HandleFunc("/videos/", s.handleVideo)
	s.mux.HandleFunc("/content/", s.handleVideoContent)
	s.mux.HandleFunc("/", s.handleIndex)

	return http.Serve(lis, s.mux)
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	var videoList []videoMetadata
	videoListWithoutEscapedId, err := s.metadataService.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, video := range videoListWithoutEscapedId {
		newVideoInfo := videoMetadata{
			Id:         video.Id,
			EscapedId:  url.PathEscape(video.Id),
			UploadTime: video.UploadedAt.Format("2006-01-02 15:04:05"),
		}
		videoList = append(videoList, newVideoInfo)
	}

	temp, _ := template.New("").Parse(indexHTML)
	if err := temp.Execute(w, videoList); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *server) handleUpload(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(32 << 20)
	file, handler, err := r.FormFile("file")
	if err != nil {
		log.Println("file upload err:", err)
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	tempDir, err := os.MkdirTemp("", "video_temp_dir_*")
	if err != nil {
		log.Println("create temp dir err:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(tempDir)

	dst, err := os.Create(filepath.Join(tempDir, handler.Filename))
	if err != nil {
		log.Println("create temp file err:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	videoId := strings.TrimSuffix(handler.Filename, filepath.Ext(handler.Filename))
	currentTime := time.Now()

	err = s.metadataService.Create(videoId, currentTime)
	if err != nil {
		http.Error(w, "Video Id already exists.", http.StatusConflict)
		return
	}

	manifestPath := filepath.Join(tempDir, "manifest.mpd")
	inputFilePath := filepath.Join(tempDir, handler.Filename)

	cmd := exec.Command("ffmpeg",
		"-i", inputFilePath, // input file
		"-c:v", "libx264", // video codec
		"-c:a", "aac", // audio codec
		"-bf", "1", // max 1 b-frame
		"-keyint_min", "120", // minimum keyframe interval
		"-g", "120", // keyframe every 120 frames
		"-sc_threshold", "0", // scene change threshold
		"-b:v", "3000k", // video bitrate
		"-b:a", "128k", // audio bitrate
		"-f", "dash", // dash format
		"-use_timeline", "1", // use timeline
		"-use_template", "1", // use template
		"-init_seg_name", "init-$RepresentationID$.m4s", // init segment naming
		"-media_seg_name", "chunk-$RepresentationID$-$Number%05d$.m4s", // media segment naming
		"-seg_duration", "4", // segment duration in seconds
		manifestPath) // output file

	err = cmd.Run()
	if err != nil {
		log.Println("Running ffmpeg error:", err)
		return
	}

	files, err := os.ReadDir(tempDir)
	for _, file := range files {
		if filepath.Ext(file.Name()) != ".mp4" {
			content, err := os.ReadFile(filepath.Join(tempDir, file.Name()))
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			err = s.contentService.Write(videoId, file.Name(), content)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}
	}

	log.Println("Successfully uploaded video:", videoId)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) handleVideo(w http.ResponseWriter, r *http.Request) {
	videoId := r.URL.Path[len("/videos/"):]
	log.Println("Video ID:", videoId)

	findFlag := 0
	videoList, err := s.metadataService.List()
	for _, video := range videoList {
		if video.Id == videoId {
			findFlag = 1
			break
		}
	}
	if findFlag == 0 {
		http.Error(w, "Video Not Found", http.StatusNotFound)
		return
	}

	var videoData *VideoMetadata
	videoData, err = s.metadataService.Read(videoId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	temp, _ := template.New("").Parse(videoHTML)
	if err := temp.Execute(w, videoData); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (s *server) handleVideoContent(w http.ResponseWriter, r *http.Request) {
	// parse /content/<videoId>/<filename>
	videoId := r.URL.Path[len("/content/"):]
	parts := strings.Split(videoId, "/")
	if len(parts) != 2 {
		http.Error(w, "Invalid content path", http.StatusBadRequest)
		return
	}
	videoId = parts[0]
	filename := parts[1]
	log.Println("Video ID:", videoId, "Filename:", filename)

	w.Header().Set("Content-Type", "video/mp4")
	content, err := s.contentService.Read(videoId, filename)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(content)))
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
