// Lab 8: Implement a network video content service (client using consistent hashing)

package web

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type nameHashPair struct {
	name string
	hash uint64
}

func hashStringToUint64(s string) uint64 {
	sum := sha256.Sum256([]byte(s))
	return binary.BigEndian.Uint64(sum[:8])
}

// NetworkVideoContentService implements VideoContentService using a network of nodes.
type NetworkVideoContentService struct {
	AdminNode    string
	StorageNodes []string
}

func (N NetworkVideoContentService) Read(videoId string, filename string) ([]byte, error) {
	keyIdentifier := videoId + "/" + filename
	keyHash := hashStringToUint64(keyIdentifier)

	var hashList []nameHashPair
	for _, storageNode := range N.StorageNodes {
		hashList = append(hashList, nameHashPair{storageNode, hashStringToUint64(storageNode)})
	}
	sort.Slice(hashList, func(i, j int) bool {
		return hashList[i].hash < hashList[j].hash
	})

	var storagePath string
	for i := range len(hashList) - 1 {
		if keyHash >= hashList[i].hash && keyHash < hashList[i+1].hash {
			storagePath = "./storage/" + strings.Split(hashList[i].name, ":")[1]
		}
	}
	if keyHash >= hashList[len(hashList)-1].hash || keyHash < hashList[0].hash {
		storagePath = "./storage/" + strings.Split(hashList[len(hashList)-1].name, ":")[1]
	}

	filePath := filepath.Join(storagePath, videoId, filename)
	return os.ReadFile(filePath)
}

func (N NetworkVideoContentService) Write(videoId string, filename string, data []byte) error {
	keyIdentifier := videoId + "/" + filename
	keyHash := hashStringToUint64(keyIdentifier)

	var hashList []nameHashPair
	for _, storageNode := range N.StorageNodes {
		hashList = append(hashList, nameHashPair{storageNode, hashStringToUint64(storageNode)})
	}
	sort.Slice(hashList, func(i, j int) bool {
		return hashList[i].hash < hashList[j].hash
	})

	var storagePath string
	for i := range len(hashList) - 1 {
		if keyHash >= hashList[i].hash && keyHash < hashList[i+1].hash {
			storagePath = "./storage/" + strings.Split(hashList[i].name, ":")[1]
		}
	}
	if keyHash >= hashList[len(hashList)-1].hash || keyHash < hashList[0].hash {
		storagePath = "./storage/" + strings.Split(hashList[len(hashList)-1].name, ":")[1]
	}

	dirPath := filepath.Join(storagePath, videoId)
	err := os.MkdirAll(dirPath, os.ModePerm)
	err = os.WriteFile(filepath.Join(dirPath, filename), data, 0666)
	return err
}

// Uncomment the following line to ensure NetworkVideoContentService implements VideoContentService
var _ VideoContentService = (*NetworkVideoContentService)(nil)
