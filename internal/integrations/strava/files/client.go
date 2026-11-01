// Package files reads and parses Strava ActivityFiles.
package files

import (
	"context"
	"io"
	"mime"
	"time"

	"github.com/ericbutera/move/internal/activities"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

const (
	MaxActivityFileSize = 4 << 20
	filePageSize        = 64 << 10
)

// ValidActivityFile bounds the ActivityFile descriptor before any file read or workflow submission.
func ValidActivityFile(fileInfo *stravav1.RetainedSource) bool {
	mediaType, _, err := mime.ParseMediaType(fileInfo.GetMediaType())

	return err == nil && mediaType == "application/json" && fileInfo.GetByteLength() > 0 &&
		fileInfo.GetByteLength() <= MaxActivityFileSize
}

type FileClient interface {
	ReadSource(context.Context, *stravav1.ReadSourceRequest, ...grpc.CallOption) (*stravav1.ReadSourceResponse, error)
}

// Client opens authenticated retained data without buffering the whole activity.
type Client struct {
	client  FileClient
	timeout time.Duration
}

func NewClient(client FileClient, timeout time.Duration) *Client {
	return &Client{client: client, timeout: timeout}
}

func (reader *Client) Open(
	ctx context.Context, userID uuid.UUID, fileInfo *stravav1.RetainedSource,
) (io.Reader, error) {
	if !ValidActivityFile(fileInfo) {
		return nil, activities.ErrInvalidActivityFile
	}

	stream := &fileReader{reader: reader, userID: userID, fileInfo: fileInfo}

	return readFunc(func(output []byte) (int, error) { return stream.read(ctx, output) }), nil
}

type readFunc func([]byte) (int, error)

func (read readFunc) Read(output []byte) (int, error) { return read(output) }

type fileReader struct {
	reader   *Client
	userID   uuid.UUID
	fileInfo *stravav1.RetainedSource
	offset   uint64
	pending  []byte
}

func (stream *fileReader) read(ctx context.Context, output []byte) (int, error) {
	if len(output) == 0 {
		return 0, nil
	}

	if len(stream.pending) == 0 {
		if stream.offset == stream.fileInfo.GetByteLength() {
			return 0, io.EOF
		}

		if err := stream.nextPage(ctx); err != nil {
			return 0, err
		}
	}

	n := copy(output, stream.pending)
	stream.pending = stream.pending[n:]

	return n, nil
}

func (stream *fileReader) nextPage(ctx context.Context) error {
	call, cancel := context.WithTimeout(ctx, stream.reader.timeout)
	defer cancel()

	page, err := stream.reader.client.ReadSource(call, &stravav1.ReadSourceRequest{
		OwnerId: stream.userID.String(), SourceId: stream.fileInfo.GetSourceId(),
		Offset: stream.offset, Limit: filePageSize,
	}, grpc.MaxCallRecvMsgSize(filePageSize+1024))
	if err != nil {
		return err
	}

	next := stream.offset + uint64(len(page.GetData()))
	if !proto.Equal(page.GetSource(), stream.fileInfo) || len(page.GetData()) == 0 ||
		len(page.GetData()) > filePageSize || next > stream.fileInfo.GetByteLength() ||
		page.GetNextOffset() != next || page.GetEof() != (next == stream.fileInfo.GetByteLength()) {
		return activities.ErrInvalidActivityFile
	}

	stream.offset, stream.pending = next, page.GetData()

	return nil
}
