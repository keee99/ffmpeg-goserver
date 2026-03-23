package filemanager

import "io"

// Source describes where the incoming file comes from
type Source struct {
	Type     SourceType // Upload | S3URL | HttpURL | LocalPath
	Value    string     // the actual URL / path
	Reader   io.Reader  // for direct uploads
	Filename string
}

type SourceType string

const (
	SourceUpload SourceType = "upload" // multipart from HTTP
	// SourceS3        SourceType = "s3"     // s3://bucket/key
	SourceHTTP      SourceType = "http"  // arbitrary URL
	SourceLocalPath SourceType = "local" // already on disk
)
