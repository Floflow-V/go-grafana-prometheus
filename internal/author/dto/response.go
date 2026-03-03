package dto

import "go-grafana-prometheus/internal/model"

type AuthorResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func ToAuthorResponse(author *model.Author) *AuthorResponse {
	return &AuthorResponse{
		ID:   author.ID.String(),
		Name: author.Name,
	}
}
