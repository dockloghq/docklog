package models

import "github.com/golang-jwt/jwt/v5"

type Container struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Image          string   `json:"image"`
	State          string   `json:"state"`
	Created        int64    `json:"created"`
	Status         string   `json:"status"`
	Health         string   `json:"health,omitempty"`
	CPULimit       float64  `json:"cpu_limit"`
	MemLimit       int64    `json:"mem_limit"`
	CPU            float64  `json:"cpu"`
	Memory         int64    `json:"memory"`
	NetRx          uint64   `json:"net_rx"`
	NetTx          uint64   `json:"net_tx"`
	NetRxRate      float64  `json:"net_rx_rate"`
	NetTxRate      float64  `json:"net_tx_rate"`
	BlkRead        uint64   `json:"blk_read"`
	BlkWrite       uint64   `json:"blk_write"`
	BlkReadRate    float64  `json:"blk_read_rate"`
	BlkWriteRate   float64  `json:"blk_write_rate"`
	IsSwarm        bool     `json:"is_swarm"`
	SwarmService   string   `json:"swarm_service,omitempty"`
	ComposeProject string   `json:"compose_project,omitempty"`
	ComposeService string   `json:"compose_service,omitempty"`
	ComposeDir     string `json:"compose_dir,omitempty"`
	ComposeFiles   string `json:"compose_files,omitempty"`
	Ports          []string `json:"ports,omitempty"`
}

type UserClaims struct {
	ID                 int    `json:"id"`
	Username           string `json:"username"`
	IsAdmin            bool   `json:"is_admin"`
	IsRestrictedAccess bool   `json:"is_restricted_access"`
	CanStart           bool   `json:"can_start"`
	CanStop            bool   `json:"can_stop"`
	CanRestart         bool   `json:"can_restart"`
	CanDelete          bool   `json:"can_delete"`
	CanShell           bool   `json:"can_shell"`
	CanViewSystem      bool   `json:"can_view_system"`
	AllowedContainers  string `json:"allowed_containers"`
	IsActive           bool   `json:"is_active"`
	PasswordVersion    int    `json:"password_version"`
	TokenType          string `json:"token_type,omitempty"`
	jwt.RegisteredClaims
}

type User struct {
	ID                 int    `json:"id"`
	Username           string `json:"username"`
	IsAdmin            bool   `json:"is_admin"`
	PasswordChanged    bool   `json:"password_changed"`
	CanStart           bool   `json:"can_start"`
	CanStop            bool   `json:"can_stop"`
	CanRestart         bool   `json:"can_restart"`
	CanDelete          bool   `json:"can_delete"`
	CanShell           bool   `json:"can_shell"`
	CanViewSystem      bool   `json:"can_view_system"`
	IsRestrictedAccess bool   `json:"is_restricted_access"`
	AllowedContainers  string `json:"allowed_containers"`
	IsActive           bool   `json:"is_active"`
	// SSOOnly is set for accounts without a password in DockLog.
	SSOOnly bool `json:"sso_only"`
}

// SamePermissions reports whether both users may see and do the same.
func (a *UserClaims) SamePermissions(b *UserClaims) bool {
	return a.IsAdmin == b.IsAdmin && a.IsRestrictedAccess == b.IsRestrictedAccess &&
		a.AllowedContainers == b.AllowedContainers && a.CanViewSystem == b.CanViewSystem &&
		a.CanStart == b.CanStart && a.CanStop == b.CanStop && a.CanRestart == b.CanRestart &&
		a.CanDelete == b.CanDelete && a.CanShell == b.CanShell
}
