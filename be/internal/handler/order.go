package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go"
	"go-snap/internal/entity"
	"go-snap/internal/model"
	"go-snap/internal/service"
	"gorm.io/gorm"
)

func safeErrorMsg(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(*midtrans.Error); ok {
		return e.GetMessage()
	}
	return err.Error()
}

type OrderHandler struct {
	DB       *gorm.DB
	Midtrans *service.MidtransService
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req model.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	if len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Items required"})
		return
	}

	var orderItems []model.OrderItem
	var grossAmount int64
	for _, it := range req.Items {
		pid, err := uuid.Parse(it.ProductID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Product not found: " + it.ProductID})
			return
		}
		var p entity.Product
		if err := h.DB.First(&p, "id = ?", pid).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Product not found: " + it.ProductID})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		orderItems = append(orderItems, model.OrderItem{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
			Price:     p.Price,
			Name:      p.Name,
		})
		grossAmount += p.Price * int64(it.Quantity)
	}

	orderID := "ORD-" + uuid.New().String()[:8]
	token, redirectURL, err := h.Midtrans.CreateTransaction(orderID, grossAmount, orderItems)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": safeErrorMsg(err)})
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		ord := entity.Order{
			OrderID:     orderID,
			GrossAmount: grossAmount,
			Status:      "pending",
			SnapToken:   token,
		}
		if err := tx.Create(&ord).Error; err != nil {
			return err
		}
		if err := tx.Create(&entity.Payment{OrderID: orderID, Status: "pending", Amount: grossAmount}).Error; err != nil {
			return err
		}
		for _, it := range orderItems {
			pid, _ := uuid.Parse(it.ProductID)
			if err := tx.Create(&entity.OrderItem{
				OrderID:   orderID,
				ProductID: pid,
				Quantity:  it.Quantity,
				Price:     it.Price,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_id":     orderID,
		"snap_token":   token,
		"redirect_url": redirectURL,
	})
}

func (h *OrderHandler) Notification(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}
	orderID, _ := payload["order_id"].(string)
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order_id required"})
		return
	}
	status, _ := payload["transaction_status"].(string)
	paymentType, _ := payload["payment_type"].(string)
	transactionID, _ := payload["transaction_id"].(string)

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entity.Order{}).Where("order_id = ?", orderID).Updates(map[string]interface{}{
			"status": status, "payment_type": paymentType, "updated_at": time.Now(),
		}).Error; err != nil {
			return err
		}
		upd := map[string]interface{}{
			"transaction_id": transactionID, "payment_type": paymentType, "status": status, "updated_at": time.Now(),
		}
		if status == "settlement" || status == "capture" {
			now := time.Now()
			upd["paid_at"] = now
		}
		return tx.Model(&entity.Payment{}).Where("order_id = ?", orderID).Updates(upd).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *OrderHandler) History(c *gin.Context) {
	var orders []entity.Order
	if err := h.DB.Preload("Payment").Preload("Items.Product").Order("created_at DESC").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	result := make([]model.OrderHistory, 0, len(orders))
	for _, o := range orders {
		oh := model.OrderHistory{
			OrderID:     o.OrderID,
			GrossAmount: o.GrossAmount,
			Status:      o.Status,
			CreatedAt:   o.CreatedAt.Format(time.RFC3339),
		}
		if o.Payment != nil {
			oh.Payment = &model.Payment{
				ID:            o.Payment.ID.String(),
				OrderID:       o.Payment.OrderID,
				TransactionID: o.Payment.TransactionID,
				PaymentType:   o.Payment.PaymentType,
				Status:        o.Payment.Status,
				Amount:        o.Payment.Amount,
				PaidAt:        o.Payment.PaidAt,
				CreatedAt:     o.Payment.CreatedAt,
				UpdatedAt:     o.Payment.UpdatedAt,
			}
		}
		for _, it := range o.Items {
			name := ""
			if it.Product.ID != uuid.Nil {
				name = it.Product.Name
			}
			oh.Items = append(oh.Items, model.OrderHistoryItem{
				ProductID:   it.ProductID.String(),
				ProductName: name,
				Quantity:    it.Quantity,
				Price:       it.Price,
				Subtotal:    it.Price * int64(it.Quantity),
			})
		}
		result = append(result, oh)
	}
	c.JSON(http.StatusOK, result)
}
