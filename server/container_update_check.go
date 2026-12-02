package server

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"docklog/access"
	"docklog/config"
	"docklog/containers"
	"docklog/db"
	"docklog/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/moby/moby/client"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

const (
	containerUpdateCacheTTL     = 15 * time.Minute
	containerUpdateCheckTimeout = 10 * time.Second
)

type containerUpdateDockerClient interface {
	ImageInspect(ctx context.Context, imageID string, inspectOpts ...client.ImageInspectOption) (client.ImageInspectResult, error)
	DistributionInspect(ctx context.Context, imageRef string, options client.DistributionInspectOptions) (client.DistributionInspectResult, error)
}

type ContainerUpdateStatus struct {
	ContainerID     string   `json:"container_id"`
	Image           string   `json:"image"`
	LocalImageID    string   `json:"local_image_id"`
	Status          string   `json:"status"` // "unchecked", "up_to_date", "update_available", "pinned", "local_only", "unknown", "error"
	UpdateAvailable bool     `json:"update_available"`
	LocalDigest     string   `json:"local_digest,omitempty"`
	LocalDigests    []string `json:"local_digests,omitempty"`
	RemoteDigest    string   `json:"remote_digest,omitempty"`
	PullCommand     string   `json:"pull_command,omitempty"`
	Message         string   `json:"message,omitempty"`
	Error           string   `json:"error,omitempty"`
	CheckedAt       string   `json:"checked_at,omitempty"`
	Cached          bool     `json:"cached"`
}

type cachedContainerUpdate struct {
	result    ContainerUpdateStatus
	expiresAt time.Time
}

type containerUpdateCache struct {
	mu      sync.RWMutex
	entries map[string]cachedContainerUpdate
	now     func() time.Time
}

func newContainerUpdateCache() *containerUpdateCache {
	return &containerUpdateCache{
		entries: make(map[string]cachedContainerUpdate),
		now:     time.Now,
	}
}

func (c *containerUpdateCache) get(containerID, imageRef, localImageID string) (ContainerUpdateStatus, bool) {
	c.mu.RLock()
	entry, ok := c.entries[containerID]
	c.mu.RUnlock()
	if !ok {
		return ContainerUpdateStatus{}, false
	}
	if !c.now().Before(entry.expiresAt) || entry.result.Image != imageRef || entry.result.LocalImageID != localImageID {
		return ContainerUpdateStatus{}, false
	}
	out := entry.result
	out.Cached = true
	return out, true
}

func (c *containerUpdateCache) set(containerID string, res ContainerUpdateStatus) {
	c.mu.Lock()
	c.entries[containerID] = cachedContainerUpdate{
		result:    res,
		expiresAt: c.now().Add(containerUpdateCacheTTL),
	}
	c.mu.Unlock()
}

func (c *containerUpdateCache) check(
	ctx context.Context,
	cli containerUpdateDockerClient,
	containerID string,
	imageRef string,
	localImageID string,
	force bool,
) ContainerUpdateStatus {
	imageRef = strings.TrimSpace(imageRef)
	checkedAt := c.now().UTC().Format(time.RFC3339)

	if imageRef == "" {
		return ContainerUpdateStatus{
			ContainerID:  containerID,
			LocalImageID: localImageID,
			Status:       "unknown",
			Message:      "Container has no configured image reference.",
			CheckedAt:    checkedAt,
		}
	}

	if digest, pinned := extractPinnedDigest(imageRef); pinned {
		res := ContainerUpdateStatus{
			ContainerID:  containerID,
			Image:        imageRef,
			LocalImageID: localImageID,
			Status:       "pinned",
			LocalDigest:  digest,
			RemoteDigest: digest,
			Message:      "Image is pinned to an immutable SHA256 digest.",
			CheckedAt:    checkedAt,
		}
		c.set(containerID, res)
		return res
	}

	if !force {
		if cached, ok := c.get(containerID, imageRef, localImageID); ok {
			return cached
		}
	}

	localDigest, localDigests := inspectLocalDigests(ctx, cli, localImageID, imageRef)
	localTagAhead := false
	if localImageID != "" {
		if taggedImg, err := cli.ImageInspect(ctx, imageRef); err == nil && taggedImg.ID != "" && taggedImg.ID != localImageID {
			localTagAhead = true
		}
	}

	distCtx, cancel := context.WithTimeout(ctx, containerUpdateCheckTimeout)
	defer cancel()
	distRes, distErr := cli.DistributionInspect(distCtx, imageRef, client.DistributionInspectOptions{})

	if distErr != nil {
		if localTagAhead {
			res := ContainerUpdateStatus{
				ContainerID:     containerID,
				Image:           imageRef,
				LocalImageID:    localImageID,
				Status:          "update_available",
				UpdateAvailable: true,
				LocalDigest:     localDigest,
				LocalDigests:    localDigests,
				PullCommand:     "docker pull " + imageRef,
				Message:         "A newer image for this tag is already pulled locally; recreate the container to apply it.",
				CheckedAt:       checkedAt,
			}
			c.set(containerID, res)
			return res
		}
		if len(localDigests) == 0 && isRegistryNotFoundError(distErr) {
			res := ContainerUpdateStatus{
				ContainerID:  containerID,
				Image:        imageRef,
				LocalImageID: localImageID,
				Status:       "local_only",
				Message:      "Locally built or loaded image (not found on a remote registry).",
				CheckedAt:    checkedAt,
			}
			c.set(containerID, res)
			return res
		}
		// Do not cache transient registry errors so the user can retry immediately.
		return ContainerUpdateStatus{
			ContainerID:  containerID,
			Image:        imageRef,
			LocalImageID: localImageID,
			Status:       "error",
			LocalDigest:  localDigest,
			LocalDigests: localDigests,
			PullCommand:  "docker pull " + imageRef,
			Error:        summarizeDistributionError(distErr),
			CheckedAt:    checkedAt,
		}
	}

	remoteDigest := distRes.Descriptor.Digest.String()
	if remoteDigest == "" {
		return ContainerUpdateStatus{
			ContainerID:  containerID,
			Image:        imageRef,
			LocalImageID: localImageID,
			Status:       "unknown",
			LocalDigest:  localDigest,
			LocalDigests: localDigests,
			PullCommand:  "docker pull " + imageRef,
			Message:      "Registry did not return a manifest digest.",
			CheckedAt:    checkedAt,
		}
	}

	var res ContainerUpdateStatus
	switch {
	case len(localDigests) == 0 && localTagAhead:
		res = ContainerUpdateStatus{
			ContainerID:     containerID,
			Image:           imageRef,
			LocalImageID:    localImageID,
			Status:          "update_available",
			UpdateAvailable: true,
			RemoteDigest:    remoteDigest,
			PullCommand:     "docker pull " + imageRef,
			Message:         "A newer image for this tag is already pulled locally; recreate the container to apply it.",
			CheckedAt:       checkedAt,
		}
	case len(localDigests) == 0:
		res = ContainerUpdateStatus{
			ContainerID:  containerID,
			Image:        imageRef,
			LocalImageID: localImageID,
			Status:       "unknown",
			RemoteDigest: remoteDigest,
			PullCommand:  "docker pull " + imageRef,
			Message:      "Running image has no local registry digest (locally built or loaded), so exact equality cannot be verified.",
			CheckedAt:    checkedAt,
		}
	case !containsDigest(localDigests, remoteDigest):
		res = ContainerUpdateStatus{
			ContainerID:     containerID,
			Image:           imageRef,
			LocalImageID:    localImageID,
			Status:          "update_available",
			UpdateAvailable: true,
			LocalDigest:     localDigest,
			LocalDigests:    localDigests,
			RemoteDigest:    remoteDigest,
			PullCommand:     "docker pull " + imageRef,
			Message:         "A newer image digest is available in the registry.",
			CheckedAt:       checkedAt,
		}
	case localTagAhead:
		res = ContainerUpdateStatus{
			ContainerID:     containerID,
			Image:           imageRef,
			LocalImageID:    localImageID,
			Status:          "update_available",
			UpdateAvailable: true,
			LocalDigest:     localDigest,
			LocalDigests:    localDigests,
			RemoteDigest:    remoteDigest,
			PullCommand:     "docker pull " + imageRef,
			Message:         "A newer image for this tag is already pulled locally; recreate the container to apply it.",
			CheckedAt:       checkedAt,
		}
	default:
		res = ContainerUpdateStatus{
			ContainerID:     containerID,
			Image:           imageRef,
			LocalImageID:    localImageID,
			Status:          "up_to_date",
			UpdateAvailable: false,
			LocalDigest:     localDigest,
			LocalDigests:    localDigests,
			RemoteDigest:    remoteDigest,
			PullCommand:     "docker pull " + imageRef,
			Message:         "Container is running the latest image digest for this tag.",
			CheckedAt:       checkedAt,
		}
	}

	c.set(containerID, res)
	return res
}

func extractPinnedDigest(imageRef string) (string, bool) {
	if idx := strings.Index(imageRef, "@sha256:"); idx != -1 {
		return imageRef[idx+1:], true
	}
	if strings.HasPrefix(imageRef, "sha256:") {
		return imageRef, true
	}
	return "", false
}

func inspectLocalDigests(ctx context.Context, cli containerUpdateDockerClient, localImageID, imageRef string) (string, []string) {
	target := localImageID
	if target == "" {
		target = imageRef
	}
	if target == "" {
		return "", nil
	}
	imgRes, err := cli.ImageInspect(ctx, target)
	if err != nil {
		return "", nil
	}
	return extractRepoDigests(imgRes.RepoDigests, imgRes.Descriptor, imageRef)
}

func extractRepoDigests(repoDigests []string, desc *ocispec.Descriptor, imageRef string) (string, []string) {
	repoName := stripImageTag(imageRef)
	seen := make(map[string]struct{})
	var all []string
	var preferred string

	for _, rd := range repoDigests {
		idx := strings.LastIndex(rd, "@")
		if idx <= 0 || idx >= len(rd)-1 {
			continue
		}
		repo := rd[:idx]
		digest := rd[idx+1:]
		if _, exists := seen[digest]; !exists {
			seen[digest] = struct{}{}
			all = append(all, digest)
		}
		if preferred == "" && repoName != "" && (repo == repoName || strings.HasSuffix(repo, "/"+repoName)) {
			preferred = digest
		}
	}

	if desc != nil && desc.Digest != "" {
		d := desc.Digest.String()
		if _, exists := seen[d]; !exists {
			seen[d] = struct{}{}
			all = append(all, d)
		}
		if preferred == "" {
			preferred = d
		}
	}

	if preferred == "" && len(all) > 0 {
		preferred = all[0]
	}
	return preferred, all
}

func stripImageTag(imageRef string) string {
	if idx := strings.Index(imageRef, "@"); idx != -1 {
		imageRef = imageRef[:idx]
	}
	lastSlash := strings.LastIndex(imageRef, "/")
	lastColon := strings.LastIndex(imageRef, ":")
	if lastColon > lastSlash {
		return imageRef[:lastColon]
	}
	return imageRef
}

func containsDigest(digests []string, target string) bool {
	for _, d := range digests {
		if d == target {
			return true
		}
	}
	return false
}

func isRegistryNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") ||
		strings.Contains(msg, "no such image") ||
		strings.Contains(msg, "manifest unknown") ||
		strings.Contains(msg, "name unknown")
}

func summarizeDistributionError(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.TrimSpace(err.Error())
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "too many requests") || strings.Contains(lower, "toomanyrequests"):
		return "Registry rate limit reached; try again later."
	case strings.Contains(lower, "unauthorized") || strings.Contains(lower, "authentication required") || strings.Contains(lower, "denied"):
		return "Registry requires authentication or access was denied."
	case strings.Contains(lower, "context deadline exceeded") || strings.Contains(lower, "timeout"):
		return "Timed out contacting the image registry."
	case isRegistryNotFoundError(err):
		return "Image tag or manifest was not found in the registry."
	default:
		return msg
	}
}

func inspectAuthorizedContainer(c echo.Context, cli *client.Client, id string) (client.ContainerInspectResult, string, string, int, string) {
	var dbIsAdmin bool
	var userID int
	if userVal := c.Get("user"); userVal != nil {
		if token, ok := userVal.(*jwt.Token); ok && token != nil {
			if userClaims, ok := token.Claims.(*models.UserClaims); ok && userClaims != nil {
				userID = userClaims.ID
				db.DB.QueryRow("SELECT COALESCE(is_admin, 0) FROM users WHERE id = ?", userID).Scan(&dbIsAdmin)
			}
		}
	}
	if config.AuthDisabled {
		dbIsAdmin = true
	}

	container, err := cli.ContainerInspect(context.Background(), id, client.ContainerInspectOptions{})
	if err != nil {
		return container, "", "", http.StatusNotFound, "Container not found"
	}

	containerName := strings.TrimPrefix(container.Container.Name, "/")
	if !dbIsAdmin && userID > 0 {
		patterns := access.GetAuthorizedPatterns(userID)
		authorized := false
		for _, p := range patterns {
			if matched, _ := regexp.MatchString(p, containerName); matched {
				authorized = true
				break
			}
		}
		if !authorized {
			return container, "", "", http.StatusForbidden, "Access Denied"
		}
	}

	containerImage := ""
	if container.Container.Config != nil {
		containerImage = container.Container.Config.Image
	}
	if containers.IsExcludedContainer(containerName, containerImage) {
		return container, "", "", http.StatusNotFound, "Container not found"
	}

	return container, containerImage, container.Container.Image, http.StatusOK, ""
}
