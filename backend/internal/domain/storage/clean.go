package storage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
)

const dateDirLayout = "2006-01-02"

func (s *Service) Clean(ctx context.Context, retentionDays int) (Result, error) {
	if !ValidRetention(retentionDays) {
		return Result{}, fmt.Errorf("%w: %d", ErrInvalidRetention, retentionDays)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := s.now().Add(-time.Duration(retentionDays) * 24 * time.Hour)
	var total Result
	for _, dir := range []string{s.paths.ExecutionLogs, s.paths.ChannelMedia, s.paths.ChatUploads} {
		res, err := removeFilesBefore(ctx, dir, cutoff)
		total.Files += res.Files
		total.Bytes += res.Bytes
		if err != nil {
			return total, err
		}
	}
	removeEmptyDateDirs(s.paths.ExecutionLogs, cutoff)
	return total, nil
}

func removeFilesBefore(ctx context.Context, root string, cutoff time.Time) (Result, error) {
	var res Result
	if root == "" {
		return res, nil
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			if path == root && errors.Is(err, fs.ErrNotExist) {
				return fs.SkipAll
			}
			log.Warn("skip unreadable path during cleanup", zap.String("path", path), zap.Error(err))
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.ModTime().Before(cutoff) {
			return nil
		}
		if err := os.Remove(path); err != nil {
			log.Warn("remove old file failed", zap.String("path", path), zap.Error(err))
			return nil
		}
		res.Files++
		res.Bytes += info.Size()
		return nil
	})
	return res, err
}

func removeEmptyDateDirs(root string, cutoff time.Time) {
	if root == "" {
		return
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	cutoffDay := cutoff.Format(dateDirLayout)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := time.Parse(dateDirLayout, e.Name()); err != nil || e.Name() >= cutoffDay {
			continue
		}
		_ = os.Remove(filepath.Join(root, e.Name()))
	}
}
