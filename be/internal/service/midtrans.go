package service

import (
	"fmt"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
	"go-snap/internal/model"
)

type MidtransService struct {
	client snap.Client
}

func NewMidtransService(serverKey, env string) *MidtransService {
	s := snap.Client{}
	if env == "production" {
		s.New(serverKey, midtrans.Production)
	} else {
		s.New(serverKey, midtrans.Sandbox)
	}
	return &MidtransService{client: s}
}

func (m *MidtransService) CreateTransaction(orderID string, grossAmount int64, items []model.OrderItem) (token, redirectURL string, err error) {
	midtransItems := make([]midtrans.ItemDetails, 0, len(items))
	for _, it := range items {
		midtransItems = append(midtransItems, midtrans.ItemDetails{
			ID:    it.ProductID,
			Price: int64(it.Price),
			Qty:   int32(it.Quantity),
			Name:  it.Name,
		})
	}
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderID,
			GrossAmt: grossAmount,
		},
		CreditCard: &snap.CreditCardDetails{
			Secure: true,
		},
		Items: &midtransItems,
	}
	resp, err := m.client.CreateTransaction(req)
	// Library kadang mengembalikan err non-nil meski response sukses (token ada). Prioritaskan resp.
	if resp != nil && resp.Token != "" {
		return resp.Token, resp.RedirectURL, nil
	}
	if err != nil {
		return "", "", err
	}
	return "", "", fmt.Errorf("midtrans: no token in response")
}
