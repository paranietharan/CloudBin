package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"cloudbin-object-api/internal/object/model"
	"cloudbin-object-api/internal/object/repository"

	"github.com/google/uuid"
)

var (
	ErrNotFound             = repository.ErrNotFound
	ErrForbidden            = errors.New("forbidden")
	ErrConflict             = repository.ErrConflict
	ErrInvalidPermission    = errors.New("invalid permission: must be 'public-read' or 'private-read'")
	ErrInvalidKey           = errors.New("object key is required")
	ErrInvalidNodeConfig    = errors.New("invalid storage node configuration")
	ErrReplicationWriteFail = errors.New("failed to replicate to storage nodes")
)

type Repository interface {
	Stage(context.Context, string, []string) error
	CommitVersion(context.Context, model.ObjectRecord, *model.ObjectRecord) error
	FindByOwnerAndKey(ctx context.Context, ownerID, objectKey string) (model.ObjectRecord, error)
	SetPermissionByOwnerAndKey(ctx context.Context, ownerID, objectKey, permission string) (bool, error)
	DeleteByOwnerAndKey(ctx context.Context, ownerID, objectKey string) (bool, error)
	ListPage(ctx context.Context, ownerID, permission, keyQuery string, limit, offset int) ([]model.ObjectRecord, int, error)
}

type Service struct {
	repo              Repository
	httpClient        *http.Client
	hashRing          *HashRing
	replicationFactor int
}

func New(repo Repository, nodes []string, replicationFactor int) (*Service, error) {
	if len(nodes) < 2 {
		return nil, ErrInvalidNodeConfig
	}
	if replicationFactor < 2 {
		replicationFactor = 2
	}
	if replicationFactor > len(nodes) {
		replicationFactor = len(nodes)
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}

	return &Service{
		repo:              repo,
		httpClient:        &http.Client{Transport: transport},
		hashRing:          NewHashRing(nodes, 50),
		replicationFactor: replicationFactor,
	}, nil
}

func (s *Service) Upload(ctx context.Context, ownerID, objectKey, contentType string, data []byte) error {
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return ErrInvalidKey
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	targetNodes := s.hashRing.GetNodes(model.OwnerKey(ownerID, objectKey), s.replicationFactor)
	if len(targetNodes) < 2 {
		return ErrInvalidNodeConfig
	}
	var previous *model.ObjectRecord
	current, err := s.repo.FindByOwnerAndKey(ctx, ownerID, objectKey)
	if err == nil {
		previous = &current
	} else if !errors.Is(err, repository.ErrNotFound) {
		return err
	}
	storageKey := "_versions/" + uuid.NewString()
	if err := s.repo.Stage(ctx, storageKey, targetNodes); err != nil {
		return err
	}

	if err := s.writeReplicas(ctx, targetNodes, storageKey, contentType, data); err != nil {
		return err
	}

	sum := sha256.Sum256(data)
	record := model.ObjectRecord{
		OwnerUserID: ownerID,
		ObjectKey:   objectKey,
		StorageKey:  storageKey,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
		ETag:        hex.EncodeToString(sum[:]),
		PrimaryNode: targetNodes[0],
		ReplicaNode: targetNodes[1],
		Nodes:       targetNodes,
	}
	return s.repo.CommitVersion(ctx, record, previous)
}

func (s *Service) Download(ctx context.Context, ownerID, objectKey string) (model.ObjectRecord, io.ReadCloser, error) {
	rec, err := s.repo.FindByOwnerAndKey(ctx, ownerID, objectKey)
	if err != nil {
		return model.ObjectRecord{}, nil, err
	}

	return s.openObject(ctx, rec)
}

func (s *Service) DownloadPublic(ctx context.Context, ownerID, objectKey string) (model.ObjectRecord, io.ReadCloser, error) {
	rec, err := s.repo.FindByOwnerAndKey(ctx, ownerID, objectKey)
	if err != nil {
		return model.ObjectRecord{}, nil, err
	}
	if rec.Permission != "public-read" {
		return model.ObjectRecord{}, nil, ErrForbidden
	}

	return s.openObject(ctx, rec)
}

func (s *Service) Delete(ctx context.Context, ownerID, objectKey string) error {
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return ErrInvalidKey
	}
	return requireObject(s.repo.DeleteByOwnerAndKey(ctx, ownerID, objectKey))
}

func (s *Service) SetPermission(ctx context.Context, ownerID, objectKey, permission string) error {
	if permission != "public-read" && permission != "private-read" {
		return ErrInvalidPermission
	}
	objectKey = strings.TrimSpace(objectKey)
	if objectKey == "" {
		return ErrInvalidKey
	}
	return requireObject(s.repo.SetPermissionByOwnerAndKey(ctx, ownerID, objectKey, permission))
}

func requireObject(updated bool, err error) error {
	if err == nil && !updated {
		return ErrNotFound
	}
	return err
}

type ObjectPage struct {
	Files  []model.ObjectRecord
	Total  int
	Limit  int
	Offset int
}

func (s *Service) ListOwnerObjectsPage(ctx context.Context, ownerID, permission, keyQuery string, limit, offset int) (ObjectPage, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	permission = strings.TrimSpace(permission)
	keyQuery = strings.TrimSpace(keyQuery)

	files, total, err := s.repo.ListPage(ctx, ownerID, permission, keyQuery, limit, offset)
	if err != nil {
		return ObjectPage{}, err
	}

	return ObjectPage{Files: files, Total: total, Limit: limit, Offset: offset}, nil
}
