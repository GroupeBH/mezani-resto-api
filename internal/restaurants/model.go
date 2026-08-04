package restaurants

import "time"

const (
	TypeRestaurant = "restaurant"
	TypeBar        = "bar"
	TypeClub       = "club" // Deprecated: use lounge for new establishments.
	TypeMaquis     = "maquis"
	TypeLounge     = "lounge"
	TypeTerrace    = "terrace"
	TypeFastFood   = "fast_food"
	TypeCafe       = "cafe"
	TypeOther      = "other"

	StatusDraft     = "draft"
	StatusActive    = "active"
	StatusInactive  = "inactive"
	StatusSuspended = "suspended"

	StaffStatusActive  = "active"
	StaffStatusInvited = "invited"
	StaffStatusBlocked = "blocked"

	PermissionRestaurantRead   = "restaurant.read"
	PermissionRestaurantManage = "restaurant.manage"
	PermissionMenuManage       = "menu.manage"
	PermissionOrdersManage     = "orders.manage"
	PermissionBookingsManage   = "bookings.manage"
	PermissionStockManage      = "stock.manage"
	PermissionReportsRead      = "reports.read"
	PermissionStaffManage      = "staff.manage"

	ActivityTableBooking = "table_booking"
	ActivityDelivery     = "delivery"
	ActivityPickup       = "pickup"
	ActivityDineIn       = "dine_in"
	ActivityPOS          = "pos"
	ActivityStock        = "stock"
	ActivityReports      = "reports"
	ActivityPayments     = "payments"

	RegistrationCodePurposeOwnerRegistration = "owner_registration"
)

type Restaurant struct {
	ID                  string
	OrganizationID      string
	OwnerID             string
	Name                string
	Slug                string
	Type                string
	Description         string
	Address             Address
	Contact             Contact
	LogoURL             string
	PrimaryCurrency     string
	AcceptedCurrencies  []string
	ExchangeRate        *float64
	Timezone            string
	PaymentMethods      []string
	OperationalFeatures []string
	Status              string
	ArchivedAt          *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type Address struct {
	Line1      string
	Commune    string
	District   string
	City       string
	Country    string
	PostalCode string
}

type Contact struct {
	Email string
	Phone string
}

type Role struct {
	ID           string
	RestaurantID string
	Name         string
	Description  string
	Permissions  []string
	IsSystem     bool
}

type Grade struct {
	ID           string
	RestaurantID string
	Code         string
	Name         string
	Description  string
	SortOrder    int
	IsSystem     bool
}

type Activity struct {
	Code        string
	Name        string
	Description string
	Enabled     bool
}

type StaffMember struct {
	ID           string
	RestaurantID string
	UserID       string
	RoleID       string
	GradeID      string
	GradeName    string
	FirstName    string
	LastName     string
	Email        string
	Username     string
	Phone        string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
	RegisteredAt *time.Time
	UpdatedAt    time.Time
}

type RegistrationCode struct {
	ID           string
	RestaurantID string
	StaffID      string
	CodeHash     string
	Purpose      string
	ExpiresAt    time.Time
	UsedAt       *time.Time
	CreatedAt    time.Time
}

func (c RegistrationCode) IsUsable(now time.Time) bool {
	return c.UsedAt == nil && now.Before(c.ExpiresAt)
}

func IsKnownType(value string) bool {
	switch value {
	case TypeRestaurant, TypeBar, TypeClub, TypeMaquis, TypeLounge, TypeTerrace, TypeFastFood, TypeCafe, TypeOther:
		return true
	default:
		return false
	}
}

func IsKnownStatus(value string) bool {
	switch value {
	case StatusDraft, StatusActive, StatusInactive, StatusSuspended:
		return true
	default:
		return false
	}
}
