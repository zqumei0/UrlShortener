package link

import (
	"errors"
	"time"
)

type LinkStatus string

const (
	StatusActive      LinkStatus = "ACTIVE"
	StatusDeleted     LinkStatus = "DELETED"
	StatusBlocked     LinkStatus = "BLOCKED"
	StatusPendingScan LinkStatus = "PENDING_SCAN"
)

type ShortLink struct {
	ShortCode      string
	DestinationURL string
	OwnerID        *string
	Status         LinkStatus
	CreatedAt      time.Time
	ExpiresAt      *time.Time
	DeletedAt      *time.Time
	Version        int64
}

func NewShortLink(
	code string,
	destinationURL string,
	ownerID *string,
	expiresAt *time.Time,
	now time.Time,
) (*ShortLink, error) {
	if code == "" {
		return nil, errors.New("short code cannot be empty")
	}

	if destinationURL == "" {
		return nil, errors.New("destination URL cannot be empty")
	}

	if expiresAt != nil && !expiresAt.After(now) {
		return nil, errors.New("expiration timestamp must be after creation")
	}

	return &ShortLink{
		ShortCode:      code,
		DestinationURL: destinationURL,
		OwnerID:        ownerID,
		Status:         StatusActive,
		CreatedAt:      now,
		ExpiresAt:      expiresAt,
		DeletedAt:      nil,
		Version:        1,
	}, nil
}

func (l *ShortLink) IsExpired(now time.Time) bool {
	return l.ExpiresAt != nil && !now.Before(*l.ExpiresAt)
}

func (l *ShortLink) CanRedirect(now time.Time) bool {
	if l.IsExpired(now) {
		return false
	}

	if l.Status == StatusActive {
		return true
	}

	return false
}

func (l *ShortLink) Delete(now time.Time) error {
	switch l.Status {
	case StatusDeleted:
		return nil
	case StatusActive, StatusBlocked, StatusPendingScan:
		l.Status = StatusDeleted
		l.DeletedAt = &now
		l.Version++
		return nil
	default:
		return errors.New("unrecognized link status")
	}
}
