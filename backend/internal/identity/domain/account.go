package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type AccountStatus string

const (
	AccountInvited    AccountStatus = "invited"
	AccountActive     AccountStatus = "active"
	AccountDisabled   AccountStatus = "disabled"
	AccountAnonymized AccountStatus = "anonymized"
)

type AdminAccount struct {
	ID              uuid.UUID
	Email           string
	EmailNormalized string
	DisplayName     string
	Status          AccountStatus
	AuthVersion     int64
	Version         int64
	ActivatedAt     *time.Time
	DisabledAt      *time.Time
	AnonymizedAt    *time.Time
}

func NewAdminAccount(id uuid.UUID, email, emailNormalized, displayName string, status AccountStatus, authVersion, version int64) (AdminAccount, error) {
	if id == uuid.Nil || authVersion <= 0 || version <= 0 ||
		(status != AccountInvited && status != AccountActive && status != AccountDisabled && status != AccountAnonymized) {
		return AdminAccount{}, invalid()
	}
	identityEmpty := email == "" && emailNormalized == "" && displayName == ""
	if status == AccountAnonymized && !identityEmpty || status != AccountAnonymized && (strings.TrimSpace(email) == "" || strings.TrimSpace(emailNormalized) == "" || strings.TrimSpace(displayName) == "") {
		return AdminAccount{}, invalid()
	}
	return AdminAccount{ID: id, Email: email, EmailNormalized: emailNormalized, DisplayName: displayName, Status: status, AuthVersion: authVersion, Version: version}, nil
}

func (a *AdminAccount) Activate(at time.Time) error {
	if a.Status != AccountInvited {
		return invalid()
	}
	a.Status, a.ActivatedAt = AccountActive, &at
	a.AuthVersion++
	a.Version++
	return nil
}

func (a *AdminAccount) Disable(at time.Time) error {
	if a.Status != AccountActive {
		return invalid()
	}
	a.Status, a.DisabledAt = AccountDisabled, &at
	a.AuthVersion++
	a.Version++
	return nil
}

func (a *AdminAccount) Enable(_ time.Time) error {
	if a.Status != AccountDisabled {
		return invalid()
	}
	a.Status, a.DisabledAt = AccountActive, nil
	a.AuthVersion++
	a.Version++
	return nil
}

func (a *AdminAccount) Anonymize(at time.Time) error {
	if a.Status == AccountAnonymized {
		return invalid()
	}
	a.Email, a.EmailNormalized, a.DisplayName = "", "", ""
	a.Status, a.AnonymizedAt, a.DisabledAt = AccountAnonymized, &at, nil
	a.AuthVersion++
	a.Version++
	return nil
}
