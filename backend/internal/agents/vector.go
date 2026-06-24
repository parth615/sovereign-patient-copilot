package agents

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	pb "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Updated configuration for the dedicated embedding model
const collectionName = "patient_records_v2"
const ollamaEmbedURL = "http://localhost:11434/api/embeddings"
const embedModel = "nomic-embed-text"

type EmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type EmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

func GetLocalEmbedding(text string) ([]float32, error) {
	reqBody := EmbedRequest{Model: embedModel, Prompt: text}
	jsonData, _ := json.Marshal(reqBody)

	resp, err := http.Post(ollamaEmbedURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var embedResp EmbedResponse
	if err := json.Unmarshal(bodyBytes, &embedResp); err != nil {
		return nil, err
	}

	return embedResp.Embedding, nil
}

func connectQdrant() (pb.CollectionsClient, pb.PointsClient, *grpc.ClientConn, error) {
	conn, err := grpc.Dial("localhost:6334", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, nil, err
	}
	return pb.NewCollectionsClient(conn), pb.NewPointsClient(conn), conn, nil
}

func EnsureCollection() error {
	colClient, _, conn, err := connectQdrant()
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx := context.Background()
	_, err = colClient.Get(ctx, &pb.GetCollectionInfoRequest{CollectionName: collectionName})
	
	if err != nil {
		_, err = colClient.Create(ctx, &pb.CreateCollection{
			CollectionName: collectionName,
			VectorsConfig: &pb.VectorsConfig{
				Config: &pb.VectorsConfig_Params{
					Params: &pb.VectorParams{
						Size:     768, // Updated to match nomic-embed-text dimensions
						Distance: pb.Distance_Cosine,
					},
				},
			},
		})
		return err
	}
	return nil
}

func ProcessAndStorePDF(text string, docID string) error {
	if err := EnsureCollection(); err != nil {
		return err
	}

	_, pointsClient, conn, err := connectQdrant()
	if err != nil {
		return err
	}
	defer conn.Close()

	chunks := strings.Split(text, "\n\n")
	var points []*pb.PointStruct

	for i, chunk := range chunks {
		cleanChunk := strings.TrimSpace(chunk)
		if len(cleanChunk) < 10 {
			continue
		}

		vector, err := GetLocalEmbedding(cleanChunk)
		// Safeguard added to prevent empty vectors from crashing Qdrant
		if err != nil || len(vector) == 0 {
			continue
		}

		points = append(points, &pb.PointStruct{
			Id:      &pb.PointId{PointIdOptions: &pb.PointId_Num{Num: uint64(i + 1)}},
			Vectors: &pb.Vectors{VectorsOptions: &pb.Vectors_Vector{Vector: &pb.Vector{Data: vector}}},
			Payload: map[string]*pb.Value{
				"text":   {Kind: &pb.Value_StringValue{StringValue: cleanChunk}},
				"doc_id": {Kind: &pb.Value_StringValue{StringValue: docID}},
			},
		})
	}

	if len(points) == 0 {
		return fmt.Errorf("no valid vectors generated for document")
	}

	ctx := context.Background()
	_, err = pointsClient.Upsert(ctx, &pb.UpsertPoints{
		CollectionName: collectionName,
		Points:         points,
	})
	return err
}

func SearchCitations(query string) (string, error) {
	_, pointsClient, conn, err := connectQdrant()
	if err != nil {
		return "", err
	}
	defer conn.Close()

	queryVector, err := GetLocalEmbedding(query)
	if err != nil || len(queryVector) == 0 {
		return "", fmt.Errorf("failed to generate query vector")
	}

	ctx := context.Background()
	res, err := pointsClient.Search(ctx, &pb.SearchPoints{
		CollectionName: collectionName,
		Vector:         queryVector,
		Limit:          1, // Pull the top 1 most relevant chunk
		WithPayload:    &pb.WithPayloadSelector{SelectorOptions: &pb.WithPayloadSelector_Enable{Enable: true}},
	})
	if err != nil {
		return "", err
	}

	var citations []string
	for _, hit := range res.Result {
		if textVal, ok := hit.Payload["text"]; ok {
			citations = append(citations, fmt.Sprintf("- \"%s\"", textVal.GetStringValue()))
		}
	}

	if len(citations) == 0 {
		return "No direct citations found in the document.", nil
	}

	return strings.Join(citations, "\n"), nil
}