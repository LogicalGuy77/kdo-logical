// Package docker provides Docker adapter implementations for the container repository port.
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
)

// ImageAdapter provides image management operations.
type ImageAdapter struct {
	client *client.Client
}

// NewImageAdapter creates a new ImageAdapter.
func NewImageAdapter(cli *client.Client) *ImageAdapter {
	return &ImageAdapter{client: cli}
}

// Exists checks if an image exists locally.
func (a *ImageAdapter) Exists(ctx context.Context, imageName string) (bool, error) {
	_, err := a.client.ImageInspect(ctx, imageName)
	if err != nil {
		if cerrdefs.IsNotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("inspecting image: %w", err)
	}
	return true, nil
}

// Pull pulls a Docker image with progress reporting.
func (a *ImageAdapter) Pull(ctx context.Context, imageName string, progressFn func(PullProgress)) error {
	reader, err := a.client.ImagePull(ctx, imageName, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("pulling image: %w", err)
	}
	defer func() { _ = reader.Close() }()

	return a.streamPullProgress(reader, progressFn)
}

// streamPullProgress decodes and reports pull progress.
func (a *ImageAdapter) streamPullProgress(reader io.ReadCloser, progressFn func(PullProgress)) error {
	decoder := json.NewDecoder(reader)
	for {
		var progress PullProgress
		if err := decoder.Decode(&progress); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("decoding pull progress: %w", err)
		}
		if progressFn != nil {
			progressFn(progress)
		}
	}
	return nil
}

// GetInfo returns information about an image.
func (a *ImageAdapter) GetInfo(ctx context.Context, imageName string) (*ImageInfo, error) {
	inspect, err := a.client.ImageInspect(ctx, imageName)
	if err != nil {
		return nil, fmt.Errorf("inspecting image: %w", err)
	}

	return &ImageInfo{
		ID:        a.truncateID(inspect.ID),
		Size:      formatBytes(inspect.Size),
		SizeBytes: inspect.Size,
		Created:   inspect.Created,
		Tags:      inspect.RepoTags,
	}, nil
}

// truncateID returns first 12 characters of image ID.
func (a *ImageAdapter) truncateID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

// Remove removes a Docker image.
func (a *ImageAdapter) Remove(ctx context.Context, imageName string, force bool) error {
	_, err := a.client.ImageRemove(ctx, imageName, image.RemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
	if err != nil {
		return fmt.Errorf("removing image: %w", err)
	}
	return nil
}

// ListKDO lists KDO-related images.
func (a *ImageAdapter) ListKDO(ctx context.Context) ([]ImageInfo, error) {
	images, err := a.client.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing images: %w", err)
	}

	return a.filterKDOImages(images), nil
}

// filterKDOImages filters and converts images to ImageInfo.
func (a *ImageAdapter) filterKDOImages(images []image.Summary) []ImageInfo {
	var result []ImageInfo
	for i := range images {
		img := images[i]
		for _, tag := range img.RepoTags {
			if isKDOImage(tag) {
				result = append(result, ImageInfo{
					ID:        a.truncateID(img.ID),
					Size:      formatBytes(img.Size),
					SizeBytes: img.Size,
					Created:   formatUnixTime(img.Created),
					Tags:      []string{tag},
				})
			}
		}
	}
	return result
}
