package main

import (
	"context"
	"log"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	pb "media-service/proto"
)

const (
	listenAddr = ":50051"
	apiKey     = "secret-media-token"
)

// Job — внутрішній стан завдання обробки медіа.
type Job struct {
	ID              string
	ClientID        string
	Filename        string
	TargetFormat    pb.MediaFormat
	QualityLevel    int32
	Status          string
	ProgressPercent int32
	CreatedAt       int64
	CompletedAt     int64
}

type server struct {
	pb.UnimplementedMediaServiceServer
	mu   sync.RWMutex
	jobs map[string]*Job
}

func newServer() *server {
	return &server{jobs: make(map[string]*Job)}
}

// SubmitJob — Unary RPC: реєстрація завдання.
func (s *server) SubmitJob(ctx context.Context, req *pb.ProcessMediaRequest) (*pb.JobResponse, error) {
	if req.GetFilename() == "" {
		return nil, status.Error(codes.InvalidArgument, "filename is required")
	}
	if req.GetQualityLevel() < 1 || req.GetQualityLevel() > 100 {
		return nil, status.Error(codes.InvalidArgument, "quality_level must be 1..100")
	}

	jobID := uuid.New().String()
	now := time.Now().Unix()
	job := &Job{
		ID:           jobID,
		ClientID:     req.GetClientId(),
		Filename:     req.GetFilename(),
		TargetFormat: req.GetTargetFormat(),
		QualityLevel: req.GetQualityLevel(),
		Status:       "QUEUED",
		CreatedAt:    now,
	}

	s.mu.Lock()
	s.jobs[jobID] = job
	s.mu.Unlock()

	log.Printf("[STORAGE] Job registered: ID=%s Filename=%s TargetFormat=%s Status=%s",
		jobID, job.Filename, job.TargetFormat.String(), job.Status)

	return &pb.JobResponse{
		JobId:     jobID,
		Status:    job.Status,
		CreatedAt: job.CreatedAt,
	}, nil
}

// GetJobStatus — Unary RPC: поточний статус.
func (s *server) GetJobStatus(ctx context.Context, req *pb.GetJobStatusRequest) (*pb.JobStatusResponse, error) {
	s.mu.RLock()
	job, ok := s.jobs[req.GetJobId()]
	s.mu.RUnlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "job %s not found", req.GetJobId())
	}

	return &pb.JobStatusResponse{
		JobId:           job.ID,
		Status:          job.Status,
		ProgressPercent: job.ProgressPercent,
		CompletedAt:     job.CompletedAt,
	}, nil
}

// TrackProgress — Server Streaming RPC: покрокова імітація обробки.
func (s *server) TrackProgress(req *pb.GetJobStatusRequest, stream pb.MediaService_TrackProgressServer) error {
	s.mu.RLock()
	job, ok := s.jobs[req.GetJobId()]
	s.mu.RUnlock()
	if !ok {
		return status.Errorf(codes.NotFound, "job %s not found", req.GetJobId())
	}

	log.Printf("[STREAM] Client connected to track progress for JobID=%s", job.ID)

	stages := []struct {
		percent int32
		name    string
	}{
		{25, "Demuxing input stream"},
		{50, "Encoding video frames"},
		{75, "Remuxing audio and headers"},
		{100, "Process completed successfully"},
	}

	for _, stage := range stages {
		select {
		case <-stream.Context().Done():
			log.Printf("[STREAM] Client canceled tracking for JobID=%s", job.ID)
			return status.Error(codes.Canceled, "Client canceled tracking")
		case <-time.After(300 * time.Millisecond):
			s.mu.Lock()
			job.ProgressPercent = stage.percent
			if stage.percent == 100 {
				job.Status = "COMPLETED"
				job.CompletedAt = time.Now().Unix()
			} else {
				job.Status = "PROCESSING"
			}
			s.mu.Unlock()

			update := &pb.ProgressUpdate{
				JobId:           job.ID,
				CurrentStage:    stage.name,
				ProgressPercent: stage.percent,
				IsCompleted:     stage.percent == 100,
			}
			if err := stream.Send(update); err != nil {
				return err
			}
			log.Printf("[STREAM] JobID=%s -> Sent stage %q (%d%%)", job.ID, stage.name, stage.percent)
		}
	}

	log.Printf("[STREAM] Progress tracking finished for JobID=%s", job.ID)
	return nil
}

// Auth + logging Unary Interceptor (рівень 3).
func serverInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	clientAddr := "unknown"
	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		clientAddr = p.Addr.String()
	}

	md, ok := metadata.FromIncomingContext(ctx)
	authStatus := "REJECTED"
	if !ok {
		log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=%s Status=Unauthenticated Duration=%s",
			info.FullMethod, clientAddr, authStatus, time.Since(start))
		return nil, status.Error(codes.Unauthenticated, "Metadata is missing")
	}

	tokens := md.Get("x-api-key")
	if len(tokens) == 0 || tokens[0] != apiKey {
		log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=%s Status=Unauthenticated Duration=%s",
			info.FullMethod, clientAddr, authStatus, time.Since(start))
		return nil, status.Error(codes.Unauthenticated, "Invalid or missing API key")
	}

	authStatus = "SUCCESS"
	resp, err := handler(ctx, req)
	st := codes.OK
	if err != nil {
		if s, ok := status.FromError(err); ok {
			st = s.Code()
		} else {
			st = codes.Unknown
		}
	}
	log.Printf("[INTERCEPTOR] Unary call Method=%s Client=%s Auth=%s Status=%s Duration=%s",
		info.FullMethod, clientAddr, authStatus, st.String(), time.Since(start))
	return resp, err
}

func main() {
	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(serverInterceptor))
	pb.RegisterMediaServiceServer(grpcServer, newServer())

	log.Printf("[SERVER] Starting Media Processing gRPC service on %s...", listenAddr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
