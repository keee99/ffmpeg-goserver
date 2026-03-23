package filemanager

// FileHandle is what gets passed around between layers
// just a reference, not the actual bytes
type FileHandle struct {
	ID       string // uuid
	Path     string // absolute local path ffmpeg can use
	Filename string // original filename
	MimeType string
}

// FileInfo is now purely OS-level
type FileInfo struct {
	Filename  string
	SizeBytes int64
	MimeType  string
	Extension string
}
