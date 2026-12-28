package service

import (
	"context"
	"strings"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
)

const clientEmailSuggestionLimit = 50

type ClientEmailSuggestions struct {
	Emails []string `json:"emails" example:"[\"alice@example.com\",\"bob@example.com\"]"`
}

func (s *ClientService) ListUserSuggestions(ctx context.Context, search string) (ClientEmailSuggestions, error) {
	query := database.GetDB().WithContext(ctx).Model(&model.ClientRecord{}).Where("email <> ''")
	if search = strings.TrimSpace(search); search != "" {
		like := func(value string) string { return "%" + escapeLikeLiteral(value) + "%" }
		variants := []string{strings.ToLower(search), search, strings.ToUpper(search)}
		conditions := []string{"LOWER(email) LIKE ? ESCAPE '\\'"}
		args := []any{like(variants[0])}
		for _, variant := range variants {
			conditions = append(conditions, "email LIKE ? ESCAPE '\\'")
			args = append(args, like(variant))
		}
		query = query.Where("("+strings.Join(conditions, " OR ")+")", args...)
	}
	result := ClientEmailSuggestions{Emails: make([]string, 0, clientEmailSuggestionLimit)}
	err := query.Order("email").Limit(clientEmailSuggestionLimit).Pluck("email", &result.Emails).Error
	return result, err
}

type UnattachedRecord struct {
	Broken     bool   `json:"broken"`
	HasTraffic bool   `json:"hasTraffic"`
	Id         int    `json:"id"`
	Email      string `json:"email"`
	Enable     bool   `json:"enable"`
}

func (s *ClientService) Unattached(ctx context.Context) ([]UnattachedRecord, error) {
	rows := make([]UnattachedRecord, 0)
	err := database.GetDB().WithContext(ctx).Table("clients").Select("id,email,enable, EXISTS (SELECT 1 FROM client_inbounds x WHERE x.client_id=clients.id) AS broken, EXISTS (SELECT 1 FROM client_traffics t WHERE t.email=clients.email) AS has_traffic").Where("NOT EXISTS (SELECT 1 FROM client_inbounds ci JOIN inbounds i ON i.id=ci.inbound_id WHERE ci.client_id=clients.id)").Order("id").Find(&rows).Error
	return rows, err
}
