// Lab 8: Implement a network video content service (client using consistent hashing)

package web

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"net"
	"sort"
	"tritontube/internal/proto"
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
	proto.UnimplementedVideoContentAdminServiceServer
	AdminNode      string
	StorageNodes   []string
	FileNames      []string
	StorageClients map[string]proto.VideoFileStorageServiceClient
	Connections    map[string]*grpc.ClientConn
}

func NewNetworkVideoContentService(adminNode string, storageNodes []string) *NetworkVideoContentService {
	return &NetworkVideoContentService{
		AdminNode:      adminNode,
		StorageNodes:   storageNodes,
		FileNames:      make([]string, 0),
		Connections:    make(map[string]*grpc.ClientConn),
		StorageClients: make(map[string]proto.VideoFileStorageServiceClient),
	}
}

func findStoragePath(key string, nodeAddresses []string) string {
	keyHash := hashStringToUint64(key)

	var hashList []nameHashPair
	for _, storageNode := range nodeAddresses {
		hashList = append(hashList, nameHashPair{storageNode, hashStringToUint64(storageNode)})
	}
	sort.Slice(hashList, func(i, j int) bool {
		return hashList[i].hash < hashList[j].hash
	})

	var storagePath string
	for i := range len(hashList) - 1 {
		if keyHash >= hashList[i].hash && keyHash < hashList[i+1].hash {
			storagePath = hashList[i].name
		}
	}
	if keyHash >= hashList[len(hashList)-1].hash || keyHash < hashList[0].hash {
		storagePath = hashList[len(hashList)-1].name
	}

	return storagePath
}

func (N *NetworkVideoContentService) StartAdminNode() {
	listener, err := net.Listen("tcp", N.AdminNode)
	if err != nil {
		log.Println("Failed to listen on admin node:", err)
		return
	}
	grpcServer := grpc.NewServer()
	proto.RegisterVideoContentAdminServiceServer(grpcServer, N)
	if err := grpcServer.Serve(listener); err != nil {
		log.Println("Error starting admin node:", err)
		return
	}
}

func (N *NetworkVideoContentService) InitializeStorageNodes() {
	for _, address := range N.StorageNodes {
		conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Println("Failed to connect to storage node:", err)
			return
		}
		client := proto.NewVideoFileStorageServiceClient(conn)
		N.StorageClients[address] = client
		N.Connections[address] = conn
	}
}

func (N *NetworkVideoContentService) Read(videoId string, filename string) ([]byte, error) {
	keyIdentifier := videoId + "/" + filename
	storagePath := findStoragePath(keyIdentifier, N.StorageNodes)

	client := N.StorageClients[storagePath]
	ctx := context.Background()
	response, err := client.ReadFile(ctx, &proto.ReadFileRequest{FileName: keyIdentifier})
	if err != nil {
		log.Println("Failed to read file:", err)
		return nil, err
	}

	return response.GetData(), err
}

func (N *NetworkVideoContentService) Write(videoId string, filename string, data []byte) error {
	keyIdentifier := videoId + "/" + filename
	N.FileNames = append(N.FileNames, keyIdentifier)
	storagePath := findStoragePath(keyIdentifier, N.StorageNodes)
	client := N.StorageClients[storagePath]
	ctx := context.Background()
	_, err := client.WriteFile(ctx, &proto.WriteFileRequest{FileName: keyIdentifier, Data: data})
	if err != nil {
		log.Println("Failed to write file:", err)
	}
	return err
}

func (N *NetworkVideoContentService) AddNode(ctx context.Context, request *proto.AddNodeRequest) (*proto.AddNodeResponse, error) {
	var count int32
	count = 0
	newNode := request.GetNodeAddress()
	for _, storageNode := range N.StorageNodes {
		if newNode == storageNode {
			log.Println("Node already exists")
			return &proto.AddNodeResponse{MigratedFileCount: 0}, nil
		}
	}
	newStorageNodes := append(N.StorageNodes, newNode)

	conn, err := grpc.NewClient(newNode, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Println("Failed to connect to storage node:", err)
	}
	client := proto.NewVideoFileStorageServiceClient(conn)
	N.StorageClients[newNode] = client
	N.Connections[newNode] = conn

	for _, fileName := range N.FileNames {
		oldPath := findStoragePath(fileName, N.StorageNodes)
		newPath := findStoragePath(fileName, newStorageNodes)
		if oldPath != newPath {
			oldClient := N.StorageClients[oldPath]
			newClient := N.StorageClients[newPath]
			readDataResponse, _ := oldClient.ReadFile(context.Background(), &proto.ReadFileRequest{FileName: fileName})
			data := readDataResponse.GetData()
			_, err = newClient.WriteFile(context.Background(), &proto.WriteFileRequest{FileName: fileName, Data: data})
			_, err = oldClient.RemoveFile(context.Background(), &proto.RemoveFileRequest{FileName: fileName})
			count++
		}
	}
	N.StorageNodes = newStorageNodes

	return &proto.AddNodeResponse{MigratedFileCount: count}, err
}

func (N *NetworkVideoContentService) RemoveNode(ctx context.Context, request *proto.RemoveNodeRequest) (*proto.RemoveNodeResponse, error) {
	var count int32
	count = 0
	removedNode := request.GetNodeAddress()
	var removedStorageNodes []string
	for _, storageNode := range N.StorageNodes {
		if storageNode != removedNode {
			removedStorageNodes = append(removedStorageNodes, storageNode)
		}
	}
	if len(removedStorageNodes) == len(N.StorageNodes) {
		log.Println("Node does not exists:", removedStorageNodes)
		return &proto.RemoveNodeResponse{MigratedFileCount: count}, nil
	}

	var err error
	err = nil
	for _, filename := range N.FileNames {
		oldPath := findStoragePath(filename, N.StorageNodes)
		newPath := findStoragePath(filename, removedStorageNodes)
		if oldPath != newPath {
			oldClient := N.StorageClients[oldPath]
			newClient := N.StorageClients[newPath]
			readDataResponse, _ := oldClient.ReadFile(context.Background(), &proto.ReadFileRequest{FileName: filename})
			data := readDataResponse.GetData()
			_, err = newClient.WriteFile(context.Background(), &proto.WriteFileRequest{FileName: filename, Data: data})
			_, err = oldClient.RemoveFile(context.Background(), &proto.RemoveFileRequest{FileName: filename})
			count++
		}
	}
	N.StorageNodes = removedStorageNodes
	err = N.Connections[removedNode].Close()
	delete(N.Connections, removedNode)
	delete(N.StorageClients, removedNode)
	return &proto.RemoveNodeResponse{MigratedFileCount: count}, err
}

func (N *NetworkVideoContentService) ListNodes(ctx context.Context, request *proto.ListNodesRequest) (*proto.ListNodesResponse, error) {
	return &proto.ListNodesResponse{Nodes: N.StorageNodes}, nil
}

// Uncomment the following line to ensure NetworkVideoContentService implements VideoContentService
var _ VideoContentService = (*NetworkVideoContentService)(nil)
