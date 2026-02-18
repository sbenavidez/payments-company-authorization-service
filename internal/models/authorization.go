package models

import (
	"time"
)

type AuthorizationStatus string

const (
	StatusPending           AuthorizationStatus = "PENDING"
	StatusApproved          AuthorizationStatus = "APPROVED"
	StatusDeclined          AuthorizationStatus = "DECLINED"
	StatusInsufficientFunds AuthorizationStatus = "INSUFFICIENT_FUNDS"
	StatusInvalidCard       AuthorizationStatus = "INVALID_CARD"
	StatusExpiredCard       AuthorizationStatus = "EXPIRED_CARD"
	StatusFraudSuspected    AuthorizationStatus = "FRAUD_SUSPECTED"
	StatusNetworkError      AuthorizationStatus = "NETWORK_ERROR"
)

type Authorization struct {
	ID                string              `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TransactionID     string              `gorm:"type:varchar(36);index" json:"transaction_id"`
	Amount            float64             `gorm:"type:decimal(15,2);not null" json:"amount"`
	Currency          string              `gorm:"type:varchar(3);not null" json:"currency"`
	CardNumber        string              `gorm:"type:varchar(19);not null" json:"-"`
	CardNumberMasked  string              `gorm:"type:varchar(19)" json:"card_number_masked"`
	CardExpiry        string              `gorm:"type:varchar(7);not null" json:"-"`
	CardHolderName    string              `gorm:"type:varchar(100)" json:"card_holder_name"`
	MerchantID        string              `gorm:"type:varchar(50);index" json:"merchant_id"`
	MerchantName      string              `gorm:"type:varchar(100)" json:"merchant_name"`
	MerchantCategory  string              `gorm:"type:varchar(10)" json:"merchant_category_code"`
	Status            AuthorizationStatus `gorm:"type:varchar(30);not null;default:'PENDING'" json:"status"`
	AuthorizationCode string              `gorm:"type:varchar(10)" json:"authorization_code,omitempty"`
	ResponseCode      string              `gorm:"type:varchar(5)" json:"response_code"`
	ResponseMessage   string              `gorm:"type:varchar(255)" json:"response_message"`
	NetworkAuthorizer string              `gorm:"type:varchar(50)" json:"network_authorizer"`
	RequestTimestamp  time.Time           `gorm:"not null" json:"request_timestamp"`
	ResponseTimestamp *time.Time          `json:"response_timestamp,omitempty"`
	CreatedAt         time.Time           `json:"created_at"`
	UpdatedAt         time.Time           `json:"updated_at"`
}

type AuthorizationRequest struct {
	TransactionID    string       `json:"transaction_id" binding:"required"`
	Amount           float64      `json:"amount" binding:"required,gt=0"`
	Currency         string       `json:"currency" binding:"required,len=3"`
	CardInfo         CardInfo     `json:"card_info" binding:"required"`
	MerchantInfo     MerchantInfo `json:"merchant_info" binding:"required"`
}

type CardInfo struct {
	CardNumber     string `json:"card_number" binding:"required,min=13,max=19"`
	ExpiryMonth    string `json:"expiry_month" binding:"required,len=2"`
	ExpiryYear     string `json:"expiry_year" binding:"required,len=4"`
	CVV            string `json:"cvv" binding:"required,min=3,max=4"`
	CardHolderName string `json:"card_holder_name" binding:"required"`
}

type MerchantInfo struct {
	MerchantID      string `json:"merchant_id" binding:"required"`
	MerchantName    string `json:"merchant_name" binding:"required"`
	CategoryCode    string `json:"category_code"`
}

type AuthorizationResponse struct {
	ID                string              `json:"id"`
	TransactionID     string              `json:"transaction_id"`
	Status            AuthorizationStatus `json:"status"`
	AuthorizationCode string              `json:"authorization_code,omitempty"`
	ResponseCode      string              `json:"response_code"`
	ResponseMessage   string              `json:"response_message"`
	Amount            float64             `json:"amount"`
	Currency          string              `json:"currency"`
	CardNumberMasked  string              `json:"card_number_masked"`
	MerchantID        string              `json:"merchant_id"`
	MerchantName      string              `json:"merchant_name"`
	NetworkAuthorizer string              `json:"network_authorizer"`
	RequestTimestamp  time.Time           `json:"request_timestamp"`
	ResponseTimestamp *time.Time          `json:"response_timestamp,omitempty"`
}

func (a *Authorization) ToResponse() *AuthorizationResponse {
	return &AuthorizationResponse{
		ID:                a.ID,
		TransactionID:     a.TransactionID,
		Status:            a.Status,
		AuthorizationCode: a.AuthorizationCode,
		ResponseCode:      a.ResponseCode,
		ResponseMessage:   a.ResponseMessage,
		Amount:            a.Amount,
		Currency:          a.Currency,
		CardNumberMasked:  a.CardNumberMasked,
		MerchantID:        a.MerchantID,
		MerchantName:      a.MerchantName,
		NetworkAuthorizer: a.NetworkAuthorizer,
		RequestTimestamp:  a.RequestTimestamp,
		ResponseTimestamp: a.ResponseTimestamp,
	}
}

func MaskCardNumber(cardNumber string) string {
	if len(cardNumber) < 8 {
		return "****"
	}
	return cardNumber[:4] + "****" + cardNumber[len(cardNumber)-4:]
}
