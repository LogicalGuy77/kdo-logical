package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	dockeradapter "github.com/actualyze-ai/kdo/internal/adapters/docker"
	internalErrors "github.com/actualyze-ai/kdo/internal/errors"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/spf13/cobra"
)

var (
	logsFollow     bool
	logsTail       string
	logsSince      string
	logsTimestamps bool
	logsName       string
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Show container logs",
	Long: `Display logs from the KodeOps container.

Examples:
  kdo logs
  kdo logs -f
  kdo logs --tail 100
  kdo logs --since 10m
  kdo logs --timestamps`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := ensureDocker()
		if err != nil {
			return err
		}
		defer func() {
			_ = client.Close()
		}()

		ctx := context.Background()
		containers, err := client.ListKDOContainers(ctx, true)
		if err != nil {
			return err
		}
		if len(containers) == 0 {
			return internalErrors.ErrContainerNotFound
		}

		var target *dockeradapter.ContainerInfo
		if logsName != "" {
			if ctr, ok := selectContainerByName(containers, logsName); ok {
				target = ctr
			} else {
				return internalErrors.ErrContainerNotFound
			}
		} else {
			for i := range containers {
				if containers[i].State == "running" {
					target = &containers[i]
					break
				}
			}
			if target == nil {
				target = mostRecentContainer(containers)
			}
		}

		if target == nil {
			return internalErrors.ErrContainerNotFound
		}

		tail := logsTail
		if tail == "" {
			tail = "all"
		}

		since := logsSince
		if logsSince != "" {
			if dur, parseErr := parseSinceDuration(logsSince); parseErr == nil {
				since = fmt.Sprintf("%d", time.Now().Add(-dur).Unix())
			}
		}

		reader, err := client.GetContainerLogs(ctx, target.ID, dockeradapter.LogOptions{
			Follow:     logsFollow,
			Tail:       tail,
			Since:      since,
			Timestamps: logsTimestamps,
		})
		if err != nil {
			return err
		}
		defer func() {
			_ = reader.Close()
		}()

		if _, err := stdcopy.StdCopy(os.Stdout, os.Stderr, reader); err != nil && err != io.EOF {
			return err
		}
		return nil
	},
}

func init() {
	logsCmd.Flags().BoolVarP(&logsFollow, "follow", "f", false, "follow log output")
	logsCmd.Flags().StringVar(&logsTail, "tail", "", "number of lines from the end of the logs")
	logsCmd.Flags().StringVar(&logsSince, "since", "", "show logs since a duration (e.g. 10m, 1h)")
	logsCmd.Flags().BoolVarP(&logsTimestamps, "timestamps", "t", false, "show timestamps")
	logsCmd.Flags().StringVar(&logsName, "name", "", "container name")
	registerContainerNameCompletion(logsCmd)
}

func mostRecentContainer(containers []dockeradapter.ContainerInfo) *dockeradapter.ContainerInfo {
	var latest *dockeradapter.ContainerInfo
	var latestTime time.Time
	for i := range containers {
		created, err := time.Parse(time.RFC3339, containers[i].Created)
		if err != nil {
			continue
		}
		if latest == nil || created.After(latestTime) {
			latest = &containers[i]
			latestTime = created
		}
	}
	return latest
}

func parseSinceDuration(value string) (time.Duration, error) {
	if strings.HasSuffix(value, "d") {
		days := strings.TrimSuffix(value, "d")
		if d, err := strconv.Atoi(days); err == nil {
			return time.Duration(d) * 24 * time.Hour, nil
		}
	}
	return time.ParseDuration(value)
}
