package dto

import "time"

type SaveKeyRequest struct {
	PublicKey []byte `json:"public_key" swaggertype:"string" format:"byte"`
}

type UserPublicKeyResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	PublicKey []byte    `json:"public_key" swaggertype:"string" format:"byte"`
	UpdatedAt time.Time `json:"updated_at"`
}
