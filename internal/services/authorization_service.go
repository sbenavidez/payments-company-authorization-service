package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/payments-company/authorization-service/internal/models"
	"github.com/payments-company/authorization-service/internal/repository"
)

type AuthorizationService interface {
	ProcessAuthorization(req *models.AuthorizationRequest) (*models.AuthorizationResponse, error)
	GetAuthorization(id string) (*models.AuthorizationResponse, error)
	ListAuthorizations(page, pageSize int) ([]models.AuthorizationResponse, int64, error)
}

type authorizationService struct {
	repo repository.AuthorizationRepository
}

func NewAuthorizationService(repo repository.AuthorizationRepository) AuthorizationService {
	return &authorizationService{repo: repo}
}

func (s *authorizationService) ProcessAuthorization(req *models.AuthorizationRequest) (*models.AuthorizationResponse, error) {
	now := time.Now().UTC()
	
	auth := &models.Authorization{
		ID:                uuid.New().String(),
		TransactionID:     req.TransactionID,
		Amount:            req.Amount,
		Currency:          req.Currency,
		CardNumber:        req.CardInfo.CardNumber,
		CardNumberMasked:  models.MaskCardNumber(req.CardInfo.CardNumber),
		CardExpiry:        fmt.Sprintf("%s/%s", req.CardInfo.ExpiryMonth, req.CardInfo.ExpiryYear),
		CardHolderName:    req.CardInfo.CardHolderName,
		MerchantID:        req.MerchantInfo.MerchantID,
		MerchantName:      req.MerchantInfo.MerchantName,
		MerchantCategory:  req.MerchantInfo.CategoryCode,
		Status:            models.StatusPending,
		RequestTimestamp:  now,
	}

	if err := s.repo.Create(auth); err != nil {
		return nil, fmt.Errorf("failed to create authorization record: %w", err)
	}

	response := s.simulateNetworkAuthorization(auth, req)

	responseTime := time.Now().UTC()
	auth.Status = response.Status
	auth.AuthorizationCode = response.AuthorizationCode
	auth.ResponseCode = response.ResponseCode
	auth.ResponseMessage = response.ResponseMessage
	auth.NetworkAuthorizer = response.NetworkAuthorizer
	auth.ResponseTimestamp = &responseTime

	if err := s.repo.Update(auth); err != nil {
		return nil, fmt.Errorf("failed to update authorization record: %w", err)
	}

	return auth.ToResponse(), nil
}

func (s *authorizationService) simulateNetworkAuthorization(auth *models.Authorization, req *models.AuthorizationRequest) *simulatedResponse {
	networkAuthorizer := s.determineNetworkAuthorizer(req.CardInfo.CardNumber)

	time.Sleep(50 * time.Millisecond)

	response := s.determineAuthorizationOutcome(req)
	response.NetworkAuthorizer = networkAuthorizer

	return response
}

func (s *authorizationService) determineNetworkAuthorizer(cardNumber string) string {
	if len(cardNumber) == 0 {
		return "UNKNOWN"
	}

	firstDigit := cardNumber[0]
	switch firstDigit {
	case '4':
		return "VISA_NET"
	case '5':
		return "MASTERCARD_BANKNET"
	case '3':
		if len(cardNumber) >= 2 {
			secondDigit := cardNumber[1]
			if secondDigit == '4' || secondDigit == '7' {
				return "AMEX_GLOBAL"
			}
		}
		return "DINERS_PULSE"
	case '6':
		return "DISCOVER_NETWORK"
	default:
		return "GENERIC_NETWORK"
	}
}

func (s *authorizationService) determineAuthorizationOutcome(req *models.AuthorizationRequest) *simulatedResponse {
	if s.isCardExpired(req.CardInfo.ExpiryMonth, req.CardInfo.ExpiryYear) {
		return &simulatedResponse{
			Status:          models.StatusExpiredCard,
			ResponseCode:    "54",
			ResponseMessage: "Card expired",
		}
	}

	if !s.isValidCardNumber(req.CardInfo.CardNumber) {
		return &simulatedResponse{
			Status:          models.StatusInvalidCard,
			ResponseCode:    "14",
			ResponseMessage: "Invalid card number",
		}
	}

	lastDigit := req.CardInfo.CardNumber[len(req.CardInfo.CardNumber)-1]
	switch lastDigit {
	case '1':
		return &simulatedResponse{
			Status:            models.StatusApproved,
			AuthorizationCode: generateAuthCode(),
			ResponseCode:      "00",
			ResponseMessage:   "Approved",
		}
	case '2':
		return &simulatedResponse{
			Status:          models.StatusDeclined,
			ResponseCode:    "05",
			ResponseMessage: "Do not honor",
		}
	case '3':
		return &simulatedResponse{
			Status:          models.StatusInsufficientFunds,
			ResponseCode:    "51",
			ResponseMessage: "Insufficient funds",
		}
	case '4':
		return &simulatedResponse{
			Status:          models.StatusFraudSuspected,
			ResponseCode:    "59",
			ResponseMessage: "Suspected fraud",
		}
	case '5':
		return &simulatedResponse{
			Status:          models.StatusNetworkError,
			ResponseCode:    "91",
			ResponseMessage: "Issuer or switch inoperative",
		}
	default:
		if req.Amount > 10000 {
			return &simulatedResponse{
				Status:          models.StatusDeclined,
				ResponseCode:    "61",
				ResponseMessage: "Exceeds withdrawal amount limit",
			}
		}

		return &simulatedResponse{
			Status:            models.StatusApproved,
			AuthorizationCode: generateAuthCode(),
			ResponseCode:      "00",
			ResponseMessage:   "Approved",
		}
	}
}

func (s *authorizationService) isCardExpired(month, year string) bool {
	expMonth, err := strconv.Atoi(month)
	if err != nil || expMonth < 1 || expMonth > 12 {
		return true
	}

	expYear, err := strconv.Atoi(year)
	if err != nil {
		return true
	}

	now := time.Now()
	currentYear := now.Year()
	currentMonth := int(now.Month())

	if expYear < currentYear {
		return true
	}
	if expYear == currentYear && expMonth < currentMonth {
		return true
	}

	return false
}

func (s *authorizationService) isValidCardNumber(cardNumber string) bool {
	if len(cardNumber) < 13 || len(cardNumber) > 19 {
		return false
	}

	for _, c := range cardNumber {
		if c < '0' || c > '9' {
			return false
		}
	}

	return s.luhnCheck(cardNumber)
}

func (s *authorizationService) luhnCheck(cardNumber string) bool {
	var sum int
	isSecond := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		d := int(cardNumber[i] - '0')

		if isSecond {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}

		sum += d
		isSecond = !isSecond
	}

	return sum%10 == 0
}

func (s *authorizationService) GetAuthorization(id string) (*models.AuthorizationResponse, error) {
	auth, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("authorization not found: %w", err)
	}
	return auth.ToResponse(), nil
}

func (s *authorizationService) ListAuthorizations(page, pageSize int) ([]models.AuthorizationResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	authorizations, err := s.repo.FindAll(pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list authorizations: %w", err)
	}

	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count authorizations: %w", err)
	}

	responses := make([]models.AuthorizationResponse, len(authorizations))
	for i, auth := range authorizations {
		responses[i] = *auth.ToResponse()
	}

	return responses, total, nil
}

type simulatedResponse struct {
	Status            models.AuthorizationStatus
	AuthorizationCode string
	ResponseCode      string
	ResponseMessage   string
	NetworkAuthorizer string
}

func generateAuthCode() string {
	bytes := make([]byte, 3)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
