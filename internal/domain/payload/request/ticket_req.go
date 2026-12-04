package request

type UpsertTicketTypeRequest struct {
	Name         string  `json:"name" binding:"required"`
	Description  *string `json:"description"`
	SeatingType  string  `json:"seatingType"`
	OnlineQuota  int     `json:"onlineQuota"`
	OfflineQuota *int    `json:"offlineQuota"`
}
