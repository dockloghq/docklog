package server

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/moby/moby/api/types/image"
	"github.com/moby/moby/api/types/registry"
	"github.com/moby/moby/client"
	digest "github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

type fakeUpdateDockerClient struct {
	mu             sync.Mutex
	images         map[string]client.ImageInspectResult
	distByRef      map[string]client.DistributionInspectResult
	distErrByRef   map[string]error
	distCallCounts map[string]int
}

func (f *fakeUpdateDockerClient) ImageInspect(_ context.Context, imageID string, _ ...client.ImageInspectOption) (client.ImageInspectResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if res, ok := f.images[imageID]; ok {
		return res, nil
	}
	return client.ImageInspectResult{}, errors.New("No such image")
}

func (f *fakeUpdateDockerClient) DistributionInspect(_ context.Context, imageRef string, _ client.DistributionInspectOptions) (client.DistributionInspectResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.distCallCounts == nil {
		f.distCallCounts = make(map[string]int)
	}
	f.distCallCounts[imageRef]++
	if err, ok := f.distErrByRef[imageRef]; ok {
		return client.DistributionInspectResult{}, err
	}
	if res, ok := f.distByRef[imageRef]; ok {
		return res, nil
	}
	return client.DistributionInspectResult{}, errors.New("manifest unknown")
}

func TestContainerUpdateChecker_UpToDateUpdateAndCache(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 45, 0, 0, time.UTC)
	cache := newContainerUpdateCache()
	cache.now = func() time.Time { return now }

	oldDigest := digest.FromString("old-manifest")
	newDigest := digest.FromString("new-manifest")

	fakeCli := &fakeUpdateDockerClient{
		images: map[string]client.ImageInspectResult{
			"sha256:img-v1": {
				InspectResponse: image.InspectResponse{
					ID:          "sha256:img-v1",
					RepoDigests: []string{"nginx@" + oldDigest.String()},
				},
			},
			"nginx:latest": {
				InspectResponse: image.InspectResponse{
					ID:          "sha256:img-v1",
					RepoDigests: []string{"nginx@" + oldDigest.String()},
				},
			},
		},
		distByRef: map[string]client.DistributionInspectResult{
			"nginx:latest": {
				DistributionInspect: registry.DistributionInspect{
					Descriptor: ocispec.Descriptor{Digest: oldDigest},
				},
			},
		},
	}

	// 1. Up to date initially
	res1 := cache.check(context.Background(), fakeCli, "ctr-1", "nginx:latest", "sha256:img-v1", false)
	if res1.Status != "up_to_date" || res1.UpdateAvailable {
		t.Fatalf("expected up_to_date, got %+v", res1)
	}
	if res1.Cached {
		t.Fatalf("first check should not be cached")
	}

	// 2. Within 15m TTL, returns cached result without calling registry again
	fakeCli.mu.Lock()
	fakeCli.distByRef["nginx:latest"] = client.DistributionInspectResult{
		DistributionInspect: registry.DistributionInspect{
			Descriptor: ocispec.Descriptor{Digest: newDigest},
		},
	}
	fakeCli.mu.Unlock()

	now = now.Add(5 * time.Minute)
	resCached := cache.check(context.Background(), fakeCli, "ctr-1", "nginx:latest", "sha256:img-v1", false)
	if !resCached.Cached || resCached.Status != "up_to_date" {
		t.Fatalf("expected cached up_to_date result, got %+v", resCached)
	}
	if fakeCli.distCallCounts["nginx:latest"] != 1 {
		t.Fatalf("expected only 1 registry call while cached, got %d", fakeCli.distCallCounts["nginx:latest"])
	}

	// 3. Force recheck picks up new remote digest
	resForced := cache.check(context.Background(), fakeCli, "ctr-1", "nginx:latest", "sha256:img-v1", true)
	if resForced.Cached || resForced.Status != "update_available" || !resForced.UpdateAvailable {
		t.Fatalf("expected forced update_available, got %+v", resForced)
	}
	if resForced.LocalDigest != oldDigest.String() || resForced.RemoteDigest != newDigest.String() {
		t.Fatalf("unexpected digests: local=%s remote=%s", resForced.LocalDigest, resForced.RemoteDigest)
	}
	if resForced.PullCommand != "docker pull nginx:latest" {
		t.Fatalf("unexpected pull command: %q", resForced.PullCommand)
	}

	// 4. Changing running container image ID invalidates cache automatically
	fakeCli.mu.Lock()
	fakeCli.images["sha256:img-v2"] = client.ImageInspectResult{
		InspectResponse: image.InspectResponse{
			ID:          "sha256:img-v2",
			RepoDigests: []string{"nginx@" + newDigest.String()},
		},
	}
	fakeCli.images["nginx:latest"] = fakeCli.images["sha256:img-v2"]
	fakeCli.mu.Unlock()

	resRecreated := cache.check(context.Background(), fakeCli, "ctr-1", "nginx:latest", "sha256:img-v2", false)
	if resRecreated.Cached || resRecreated.Status != "up_to_date" || resRecreated.UpdateAvailable {
		t.Fatalf("expected cache invalidation on new image ID and up_to_date, got %+v", resRecreated)
	}
}

func TestContainerUpdateChecker_PinnedLocalOnlyAndTagAhead(t *testing.T) {
	cache := newContainerUpdateCache()
	pinnedDigest := digest.FromString("pinned")

	fakeCli := &fakeUpdateDockerClient{
		images: map[string]client.ImageInspectResult{
			"sha256:local-only": {
				InspectResponse: image.InspectResponse{
					ID: "sha256:local-only",
				},
			},
			"sha256:old-local": {
				InspectResponse: image.InspectResponse{
					ID:          "sha256:old-local",
					RepoDigests: []string{"app@" + pinnedDigest.String()},
				},
			},
			"myorg/app:latest": {
				InspectResponse: image.InspectResponse{
					ID: "sha256:newer-pulled-local",
				},
			},
		},
		distErrByRef: map[string]error{
			"custom-local:dev": errors.New("manifest unknown"),
		},
		distByRef: map[string]client.DistributionInspectResult{
			"myorg/app:latest": {
				DistributionInspect: registry.DistributionInspect{
					Descriptor: ocispec.Descriptor{Digest: pinnedDigest},
				},
			},
		},
	}

	// Pinned digest skips registry call cleanly
	pinnedRes := cache.check(context.Background(), fakeCli, "ctr-pin", "redis@"+pinnedDigest.String(), "sha256:any", false)
	if pinnedRes.Status != "pinned" || pinnedRes.UpdateAvailable {
		t.Fatalf("expected pinned status, got %+v", pinnedRes)
	}

	// Local-only image with no RepoDigests and manifest unknown
	localRes := cache.check(context.Background(), fakeCli, "ctr-loc", "custom-local:dev", "sha256:local-only", false)
	if localRes.Status != "local_only" || localRes.UpdateAvailable {
		t.Fatalf("expected local_only status, got %+v", localRes)
	}

	// Tag already pulled locally ahead of container's running image ID
	aheadRes := cache.check(context.Background(), fakeCli, "ctr-ahead", "myorg/app:latest", "sha256:old-local", false)
	if aheadRes.Status != "update_available" || !aheadRes.UpdateAvailable {
		t.Fatalf("expected update_available when local tag is ahead, got %+v", aheadRes)
	}
}

