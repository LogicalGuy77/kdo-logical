package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/docker/docker/api/types/image"
)

// PullImage pulls a Docker image with progress reporting.
func (c *Client) PullImage(ctx context.Context, imageName string, progressFn func(PullProgress)) error {
	reader, err := c.api.ImagePull(ctx, imageName, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}
	defer func() {
		_ = reader.Close()
	}()

	decoder := json.NewDecoder(reader)
	for {
		var progress PullProgress
		if err := decoder.Decode(&progress); err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to decode pull progress: %w", err)
		}
		if progressFn != nil {
			progressFn(progress)
		}
	}

	return nil
}

// ImageExists checks if an image exists locally.
func (c *Client) ImageExists(ctx context.Context, imageName string) (bool, error) {
	_, err := c.api.ImageInspect(ctx, imageName)
	if err != nil {
		if cerrdefs.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetImageInfo returns information about an image.
func (c *Client) GetImageInfo(ctx context.Context, imageName string) (*ImageInfo, error) {
	inspect, err := c.api.ImageInspect(ctx, imageName)
	if err != nil {
		return nil, err
	}

	return &ImageInfo{
		ID:        inspect.ID[:12],
		Size:      formatBytes(inspect.Size),
		SizeBytes: inspect.Size,
		Created:   inspect.Created,
		Tags:      inspect.RepoTags,
	}, nil
}

// RemoveImage removes a Docker image.
func (c *Client) RemoveImage(ctx context.Context, imageName string, force bool) error {
	_, err := c.api.ImageRemove(ctx, imageName, image.RemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
	return err
}

// ListKDOImages lists KDO-related images.
func (c *Client) ListKDOImages(ctx context.Context) ([]ImageInfo, error) {
	images, err := c.api.ImageList(ctx, image.ListOptions{})
	if err != nil {
		return nil, err
	}

	var result []ImageInfo
	for i := range images {
		img := images[i]
		for _, tag := range img.RepoTags {
			if isKDOImage(tag) {
				result = append(result, ImageInfo{
					ID:        img.ID[:12],
					Size:      formatBytes(img.Size),
					SizeBytes: img.Size,
					Created:   formatUnixTime(img.Created),
					Tags:      []string{tag},
				})
			}
		}
	}

	return result, nil
}
