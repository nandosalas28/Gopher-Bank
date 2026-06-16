package dto

type AccountDTO struct {
	ID            uint64  `json:"id"`
	AccountNumber string  `json:"accountNumber"`
	Balance       int64   `json:"balance"`
	Status        string  `json:"status"`
	StatusMessage *string `json:"statusMessage,omitempty"`
	CreatedAt     string  `json:"createdAt"`
	Type          string  `json:"type"`
}

type FreezeAccountForm struct {
	Justification string `json:"justification"`
	FreezeToken   string `json:"freezeToken"`
}

type UnfreezeAccountForm struct {
	Token string `json:"token"`
}
