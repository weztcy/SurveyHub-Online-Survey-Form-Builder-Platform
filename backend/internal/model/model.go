package model

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

func ID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func Now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

type User struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"password_hash,omitempty"`
	Status    string `json:"status"`
	Admin     bool   `json:"admin"`
	CreatedAt string `json:"created_at"`
}
type Workspace struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	OwnerID   string `json:"owner_id"`
	Timezone  string `json:"timezone"`
	CreatedAt string `json:"created_at"`
}
type Member struct {
	ID          string   `json:"id"`
	WorkspaceID string   `json:"workspace_id"`
	UserID      string   `json:"user_id"`
	Role        string   `json:"role"`
	CanPublish  bool     `json:"can_publish"`
	CanRead     bool     `json:"can_read"`
	CanExport   bool     `json:"can_export"`
	SurveyIDs   []string `json:"survey_ids"`
}
type Config struct {
	Options  []string `json:"options,omitempty"`
	Min      int      `json:"min"`
	Max      int      `json:"max"`
	MinLabel string   `json:"min_label,omitempty"`
	MaxLabel string   `json:"max_label,omitempty"`
	MinDate  string   `json:"min_date,omitempty"`
	MaxDate  string   `json:"max_date,omitempty"`
	MaxMB    int      `json:"max_mb,omitempty"`
	Allowed  []string `json:"allowed,omitempty"`
}
type Question struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Required bool   `json:"required"`
	Config   Config `json:"config"`
}
type Definition struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Questions   []Question `json:"questions"`
}
type Survey struct {
	ID             string     `json:"id"`
	WorkspaceID    string     `json:"workspace_id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Status         string     `json:"status"`
	Token          string     `json:"token"`
	Questions      []Question `json:"questions"`
	VersionID      string     `json:"version_id"`
	Revision       int        `json:"revision"`
	StartAt        string     `json:"start_at"`
	EndAt          string     `json:"end_at"`
	ResponseLimit  int        `json:"response_limit"`
	ThankYou       string     `json:"thank_you"`
	Public         bool       `json:"public"`
	Color          string     `json:"color"`
	Category       string     `json:"category"`
	DeletedAt      string     `json:"deleted_at,omitempty"`
	CreatedAt      string     `json:"created_at"`
	UpdatedAt      string     `json:"updated_at"`
	ResponseCount  int        `json:"response_count"`
	Availability   string     `json:"availability"`
	PublishedTitle string     `json:"published_title,omitempty"`
}
type Version struct {
	ID         string     `json:"id"`
	SurveyID   string     `json:"survey_id"`
	Number     int        `json:"number"`
	Definition Definition `json:"definition"`
	CreatedAt  string     `json:"created_at"`
}
type Response struct {
	ID          string         `json:"id"`
	SurveyID    string         `json:"survey_id"`
	VersionID   string         `json:"version_id"`
	Snapshot    Definition     `json:"snapshot"`
	Answers     map[string]any `json:"answers"`
	SubmittedAt string         `json:"submitted_at"`
	Fingerprint string         `json:"fingerprint"`
}
type Upload struct {
	ID         string `json:"id"`
	SurveyID   string `json:"survey_id"`
	VersionID  string `json:"version_id"`
	QuestionID string `json:"question_id"`
	ResponseID string `json:"response_id"`
	Filename   string `json:"filename"`
	MIME       string `json:"mime"`
	Size       int64  `json:"size"`
	CreatedAt  string `json:"created_at"`
}
type Session struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	ExpiresAt string `json:"expires_at"`
}
type Invitation struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	TokenHash   string `json:"token_hash,omitempty"`
	Status      string `json:"status"`
	ExpiresAt   string `json:"expires_at"`
	CreatedAt   string `json:"created_at"`
}
type Reset struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	ExpiresAt string `json:"expires_at"`
}
type Activity struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Actor       string `json:"actor"`
	Action      string `json:"action"`
	Target      string `json:"target"`
	CreatedAt   string `json:"created_at"`
}
type Export struct {
	ID        string `json:"id"`
	SurveyID  string `json:"survey_id"`
	UserID    string `json:"user_id"`
	Format    string `json:"format"`
	From      string `json:"from"`
	To        string `json:"to"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"created_at"`
}
