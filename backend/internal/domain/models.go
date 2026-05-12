package domain

import "time"

const (
	RoleAdmin = "admin"
	RoleUser  = "user"

	RunPending = "pending"
	RunSuccess = "success"
	RunFailed  = "failed"

	RatingLike    = "like"
	RatingDislike = "dislike"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Category struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Assistant struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	CategoryID        string     `json:"categoryId"`
	Category          *Category  `json:"category,omitempty"`
	Model             string     `json:"model"`
	SystemPrompt      string     `json:"systemPrompt,omitempty"`
	UserPromptExample string     `json:"userPromptExample"`
	Active            bool       `json:"active"`
	Tags              []string   `json:"tags"`
	Favorite          bool       `json:"favorite"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         *time.Time `json:"updatedAt,omitempty"`
}

type AssistantRun struct {
	ID            string     `json:"id"`
	AssistantID   string     `json:"assistantId"`
	AssistantName string     `json:"assistantName,omitempty"`
	UserID        string     `json:"userId"`
	UserEmail     string     `json:"userEmail,omitempty"`
	UserPrompt    string     `json:"userPrompt"`
	Output        string     `json:"output,omitempty"`
	Model         string     `json:"model"`
	Status        string     `json:"status"`
	Error         string     `json:"error,omitempty"`
	Rating        *string    `json:"rating,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     *time.Time `json:"updatedAt,omitempty"`
}

type Page struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type AssistantList struct {
	Items []Assistant `json:"items"`
	Page
}

type RunList struct {
	Items []AssistantRun `json:"items"`
	Page
}

type AssistantFilter struct {
	CategoryID      string
	Search          string
	IncludeInactive bool
	Page            int
	PageSize        int
	UserID          string
}

type RunFilter struct {
	UserID      string
	AssistantID string
	Status      string
	Page        int
	PageSize    int
}
