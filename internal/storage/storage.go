// Lab 8: Implement a network video content service (server)

package storage

import (
	"context"
	"os"
	"path/filepath"
	"tritontube/internal/proto"
)

// Implement a network video content service (server)

type Server struct {
	proto.UnimplementedVideoFileStorageServiceServer
	baseDir string
}

func NewStorageServer(baseDir string) *Server {
	return &Server{baseDir: baseDir}
}

func (s *Server) ReadFile(_ context.Context, req *proto.ReadFileRequest) (*proto.ReadFileResponse, error) {
	fileName := req.GetFileName()
	filePath := filepath.Join(s.baseDir, fileName)
	fileData, err := os.ReadFile(filePath)
	if err != nil {
		return &proto.ReadFileResponse{Data: nil, Response: "Failure"}, err
	}
	return &proto.ReadFileResponse{Data: fileData, Response: "Success"}, nil
}

func (s *Server) WriteFile(_ context.Context, req *proto.WriteFileRequest) (*proto.WriteFileResponse, error) {
	fileName := req.GetFileName()
	filePath := filepath.Join(s.baseDir, fileName)
	err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm)
	if err != nil {
		return &proto.WriteFileResponse{Response: "Failure"}, err
	}
	writeData := req.GetData()
	err = os.WriteFile(filePath, writeData, 0666)
	if err != nil {
		return &proto.WriteFileResponse{Response: "Failure"}, err
	}
	return &proto.WriteFileResponse{Response: "Success"}, nil
}

func (s *Server) RemoveFile(_ context.Context, req *proto.RemoveFileRequest) (*proto.RemoveFileResponse, error) {
	fileName := req.GetFileName()
	filePath := filepath.Join(s.baseDir, fileName)
	_, err := os.Stat(filePath)
	if err == nil {
		err = os.Remove(filePath)
		if err != nil {
			return &proto.RemoveFileResponse{Response: "Failure"}, err
		}
		return &proto.RemoveFileResponse{Response: "Success"}, nil
	} else if os.IsNotExist(err) {
		return &proto.RemoveFileResponse{Response: "Success"}, nil
	} else {
		return &proto.RemoveFileResponse{Response: "Failure"}, err
	}
}
