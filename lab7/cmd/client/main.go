package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	pb "media-service/proto"
)

const (
	serverAddr = "localhost:50051"
	apiKey     = "secret-media-token"
)

func main() {
	fmt.Println("=== Media Processing Service CLI Client ===")
	fmt.Println()

	conn, err := grpc.NewClient(serverAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewMediaServiceClient(conn)

	// ── Step 1: без автентифікації (очікуємо Unauthenticated) ──
	fmt.Println("[Step 1] Attempting RPC call WITHOUT authentication metadata...")
	ctxNoAuth, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err = client.SubmitJob(ctxNoAuth, &pb.ProcessMediaRequest{
		ClientId:     "cli-demo",
		Filename:     "input_video.mov",
		TargetFormat: pb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 80,
	})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("[ERROR] Server responded with gRPC error: %v\n", err)
		if st.Code() == codes.Unauthenticated {
			fmt.Println("[INFO] Authentication enforcement verified successfully.")
		}
	} else {
		fmt.Println("[WARN] Expected Unauthenticated, but call succeeded")
	}
	fmt.Println()

	// ── Step 2: SubmitJob з валідним x-api-key ──
	fmt.Println("[Step 2] Sending SubmitJob request with valid metadata (x-api-key: secret-media-token)...")
	md := metadata.Pairs("x-api-key", apiKey)
	ctxAuth := metadata.NewOutgoingContext(context.Background(), md)
	ctxAuth, cancel2 := context.WithTimeout(ctxAuth, 5*time.Second)
	defer cancel2()

	resp, err := client.SubmitJob(ctxAuth, &pb.ProcessMediaRequest{
		ClientId:     "cli-demo",
		Filename:     "input_video.mov",
		TargetFormat: pb.MediaFormat_MEDIA_FORMAT_MP4,
		QualityLevel: 80,
	})
	if err != nil {
		log.Fatalf("[ERROR] SubmitJob failed: %v", err)
	}
	fmt.Println("[SUCCESS] Job created successfully:")
	fmt.Printf("  - Job ID:        %s\n", resp.GetJobId())
	fmt.Printf("  - Initial State: %s\n", resp.GetStatus())
	fmt.Printf("  - Submitted At:  %s\n", time.Unix(resp.GetCreatedAt(), 0).Format("2006-01-02 15:04:05"))
	fmt.Println()

	// ── Step 3: Server Streaming TrackProgress ──
	fmt.Println("[Step 3] Subscribing to Server Streaming: TrackProgress...")
	streamCtx := metadata.NewOutgoingContext(context.Background(), md)
	stream, err := client.TrackProgress(streamCtx, &pb.GetJobStatusRequest{JobId: resp.GetJobId()})
	if err != nil {
		log.Fatalf("[ERROR] TrackProgress failed: %v", err)
	}

	for {
		update, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("[ERROR] stream recv: %v", err)
		}
		fmt.Printf("  [%d%%] %s\n", update.GetProgressPercent(), update.GetCurrentStage())
		if update.GetIsCompleted() {
			break
		}
	}
	fmt.Println()

	// ── Step 4: фінальний GetJobStatus ──
	fmt.Println("[Step 4] Checking final job status via GetJobStatus RPC...")
	statusCtx := metadata.NewOutgoingContext(context.Background(), md)
	statusCtx, cancel3 := context.WithTimeout(statusCtx, 3*time.Second)
	defer cancel3()

	stResp, err := client.GetJobStatus(statusCtx, &pb.GetJobStatusRequest{JobId: resp.GetJobId()})
	if err != nil {
		log.Fatalf("[ERROR] GetJobStatus failed: %v", err)
	}
	fmt.Printf("  - Current Status: %s\n", stResp.GetStatus())
	fmt.Printf("  - Progress:       %d%%\n", stResp.GetProgressPercent())
	if stResp.GetCompletedAt() > 0 {
		fmt.Printf("  - Completed At:   %s\n", time.Unix(stResp.GetCompletedAt(), 0).Format("2006-01-02 15:04:05"))
	}
	fmt.Println()
	fmt.Println("=== Processing pipeline finished successfully ===")
}
