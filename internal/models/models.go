package models

import (
	"time"
)

type Team struct {
	TeamName string       `json:"team_name" gorm:"primaryKey"`
	Members  []TeamMember `json:"members" gorm:"-"`
}

type TeamMember struct {
	UserID   string `json:"user_id" gorm:"primaryKey"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type User struct {
	UserID   string `json:"user_id" gorm:"primaryKey"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type PullRequest struct {
	PullRequestID     string     `json:"pull_request_id" gorm:"primaryKey"`
	PullRequestName   string     `json:"pull_request_name"`
	AuthorID          string     `json:"author_id"`
	Status            string     `json:"status" gorm:"type:varchar(20);check:status IN ('OPEN', 'MERGED')"`
	AssignedReviewers []string   `json:"assigned_reviewers" gorm:"-"`
	CreatedAt         time.Time  `json:"createdAt"`
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
}

type PullRequestShort struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}

type PRReviewer struct {
	PullRequestID string `gorm:"primaryKey"`
	UserID        string `gorm:"primaryKey"`
}

type BusinessError struct {
	Code    string
	Message string
}

func (e *BusinessError) Error() string {
	return e.Message
}
