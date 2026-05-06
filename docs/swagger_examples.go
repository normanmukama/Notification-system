package docs

// PublishEventRequestExample represents example request for publishing events
type PublishEventRequestExample struct {
	EventType      string                 `json:"event_type" example:"staff.created"`
	IdempotencyKey string                 `json:"idempotency_key,omitempty" example:"staff-456-creation"`
	Metadata       map[string]interface{} `json:"metadata,omitempty" example:"source:school-management,user_id:admin-123"`
	Payload        map[string]interface{} `json:"payload" example:"staff_id:456,name:Jane Smith,email:jane@school.com,position:Math Teacher"`
}

// Example 1: Staff Created
// swagger:model StaffCreatedExample
type StaffCreatedExample struct {
	EventType      string                 `json:"event_type" example:"staff.created"`
	IdempotencyKey string                 `json:"idempotency_key" example:"staff-456-creation"`
	Metadata       map[string]interface{} `json:"metadata" swaggertype:"object"`
	Payload        StaffPayload           `json:"payload"`
}

type StaffPayload struct {
	StaffID    int    `json:"staff_id" example:"456"`
	Name       string `json:"name" example:"Jane Smith"`
	Email      string `json:"email" example:"jane@school.com"`
	Position   string `json:"position" example:"Math Teacher"`
	Department string `json:"department" example:"Mathematics"`
	HireDate   string `json:"hire_date" example:"2026-05-04"`
}

// Example 2: Order Placed
// swagger:model OrderPlacedExample
type OrderPlacedExample struct {
	EventType      string       `json:"event_type" example:"order.placed"`
	IdempotencyKey string       `json:"idempotency_key" example:"order-789-placed"`
	Payload        OrderPayload `json:"payload"`
}

type OrderPayload struct {
	OrderID      int     `json:"order_id" example:"789"`
	CustomerID   int     `json:"customer_id" example:"123"`
	TotalAmount  float64 `json:"total_amount" example:"299.99"`
	Currency     string  `json:"currency" example:"USD"`
	OrderedItems []Item  `json:"items"`
}

type Item struct {
	ProductID int     `json:"product_id" example:"101"`
	Quantity  int     `json:"quantity" example:"2"`
	Price     float64 `json:"price" example:"149.99"`
}

// Example 3: User Registration
// swagger:model UserRegisteredExample
type UserRegisteredExample struct {
	EventType string         `json:"event_type" example:"user.registered"`
	Payload   UserRegPayload `json:"payload"`
}

type UserRegPayload struct {
	UserID       int    `json:"user_id" example:"555"`
	Email        string `json:"email" example:"john@example.com"`
	Username     string `json:"username" example:"johndoe"`
	RegisteredAt string `json:"registered_at" example:"2026-05-04T10:30:00Z"`
}
