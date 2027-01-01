package services

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"docklog/models"
)

// IsMuted reports whether alerts about the container are held back right now.
func (e *AlertEngine) IsMuted(container string) bool {
	now := time.Now().Unix()
	name := strings.TrimPrefix(container, "/")
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, mute := range e.mutes {
		if now >= mute.StartsAt && (mute.EndsAt == 0 || now < mute.EndsAt) && muteMatches(mute.Target, name) {
			return true
		}
	}
	return false
}

// muteMatches knows only * as a special sign, so a name is never read as a
// regular expression.
func muteMatches(target, name string) bool {
	expression := "(?i)^" + strings.ReplaceAll(regexp.QuoteMeta(target), `\*`, ".*") + "$"
	matched, err := regexp.MatchString(expression, name)
	return err == nil && matched
}

// Mutes lists the mutes that are active or still to come.
func (e *AlertEngine) Mutes() []models.AlertMute {
	now := time.Now().Unix()
	e.mu.RLock()
	defer e.mu.RUnlock()
	current := []models.AlertMute{}
	for _, mute := range e.mutes {
		if mute.EndsAt == 0 || mute.EndsAt > now {
			current = append(current, mute)
		}
	}
	return current
}

func (e *AlertEngine) AddMute(mute models.AlertMute) (models.AlertMute, error) {
	now := time.Now().Unix()
	mute.Target = strings.TrimPrefix(strings.TrimSpace(mute.Target), "/")
	mute.Reason = strings.TrimSpace(mute.Reason)
	if mute.StartsAt == 0 {
		mute.StartsAt = now
	}
	switch {
	case mute.Target == "":
		return mute, fmt.Errorf("choose a container, or * for all")
	case len(mute.Target) > 255 || len(mute.Reason) > 500:
		return mute, fmt.Errorf("the name or the reason is too long")
	case mute.EndsAt != 0 && mute.EndsAt <= max(now, mute.StartsAt):
		return mute, fmt.Errorf("the end must be later than the start and than now")
	}
	if err := e.repo.DeleteMutesEndedBefore(now); err != nil {
		return mute, err
	}
	id, err := e.repo.InsertMute(mute)
	if err != nil {
		return mute, err
	}
	mute.ID = id
	return mute, e.Reload()
}

func (e *AlertEngine) RemoveMute(id int64) (models.AlertMute, error) {
	for _, mute := range e.Mutes() {
		if mute.ID != id {
			continue
		}
		if err := e.repo.DeleteMute(id); err != nil {
			return mute, err
		}
		return mute, e.Reload()
	}
	return models.AlertMute{}, fmt.Errorf("this mute is already over")
}

// MutePeriod describes when a mute applies, for the audit log.
func MutePeriod(mute models.AlertMute) string {
	at := func(unix int64) string { return time.Unix(unix, 0).UTC().Format("2006-01-02 15:04 UTC") }
	if mute.EndsAt == 0 {
		return "from " + at(mute.StartsAt) + " until removed"
	}
	return "from " + at(mute.StartsAt) + " to " + at(mute.EndsAt)
}
