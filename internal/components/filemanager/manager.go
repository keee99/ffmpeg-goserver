package filemanager

import (
	"context"
	"io"
)

type filemanager struct {
	BasePath string
}

type FileManager interface {
	// Save: persist incoming file (from upload / S3 / URL) to working storage
	// returns a local path ffmpeg can operate on
	Save(ctx context.Context, source Source) (FileHandle, error)

	// Load: retrieve a processed file back out (to upload to MinIO, return to caller)
	Load(ctx context.Context, handle FileHandle) (io.ReadCloser, error)

	// Peek: inspect file metadata
	Peek(ctxContext, handle FileHandle) (FileInfo, error)

	// Clear: delete file(s) from working storage, call after op is done
	Clear(ctx context.Context, handles ...FileHandle) error
}

func NewFileManager(basepath string) *filemanager {
	if basepath == "" {
		basepath = "."
	}
	return &filemanager{
		BasePath: basepath,
	}
}

func (*filemanager) Save(ctx context.Context, source Source) (FileHandle, error) {
	panic("not implemented")
}

func (*filemanager) Load(ctx context.Context, handle FileHandle) (io.ReadCloser, error) {
	panic("not implemented")
}

func (*filemanager) Peek(ctxContext, handle FileHandle) (FileInfo, error) {
	panic("not implemented")
}

func (*filemanager) Clear(ctx context.Context, handles ...FileHandle) error {
	panic("not implemented")
}
