package accounts

import "time"

const (
	StatusActive              = "ACTIVE"
	StatusSuspended           = "SUSPENDED"
	StatusTrial               = "TRIAL"
	StatusInvited             = "INVITED"
	StatusRevoked             = "REVOKED"
	StatusExpired             = "EXPIRED"
	StatusUsed                = "USED"
	StatusInactive            = "INACTIVE"
	StatusPending             = "PENDING"
	StatusPaid                = "PAID"
	StatusCancelled           = "CANCELLED"
	StatusFailed              = "FAILED"
	StatusExpiredSubscription = "EXPIRED"
	StatusSuperseded          = "SUPERSEDED"

	RoleOwner       = "OWNER"
	RoleManager     = "MANAGER"
	RoleMember      = "MEMBER"
	RoleCashier     = "CASHIER"
	RoleWaiter      = "WAITER"
	RoleBartender   = "BARTENDER"
	RoleKitchen     = "KITCHEN"
	RoleStorekeeper = "STOREKEEPER"
	RoleAccountant  = "ACCOUNTANT"

	PermissionEstablishmentRead    = "establishment:read"
	PermissionEstablishmentCreate  = "establishment:create"
	PermissionEstablishmentUpdate  = "establishment:update"
	PermissionEstablishmentArchive = "establishment:archive"
	PermissionMemberRead           = "member:read"
	PermissionMemberCreate         = "member:create"
	PermissionMemberUpdate         = "member:update"
	PermissionMemberRemove         = "member:remove"
	PermissionReportRead           = "report:read"
	PermissionOrderRead            = "order:read"
	PermissionOrderCreate          = "order:create"
	PermissionPaymentProcess       = "payment:process"
	PermissionStockManage          = "stock:manage"
)

var ownerPermissions = []string{
	PermissionEstablishmentRead,
	PermissionEstablishmentCreate,
	PermissionEstablishmentUpdate,
	PermissionEstablishmentArchive,
	PermissionMemberRead,
	PermissionMemberCreate,
	PermissionMemberUpdate,
	PermissionMemberRemove,
	PermissionReportRead,
	PermissionOrderRead,
	PermissionOrderCreate,
	PermissionPaymentProcess,
	PermissionStockManage,
}

var managerPermissions = []string{
	PermissionEstablishmentRead,
	PermissionEstablishmentUpdate,
	PermissionMemberRead,
	PermissionMemberCreate,
	PermissionMemberUpdate,
	PermissionReportRead,
	PermissionOrderRead,
	PermissionOrderCreate,
	PermissionPaymentProcess,
	PermissionStockManage,
}

type User struct {
	ID           string
	FirstName    string
	LastName     string
	Email        string
	Phone        string
	Username     string
	PasswordHash string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Organization struct {
	ID                string
	Name              string
	Slug              string
	OwnerUserID       string
	Status            string
	MaxEstablishments *int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type OrganizationMembership struct {
	ID             string
	UserID         string
	OrganizationID string
	Role           string
	Permissions    []string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Establishment struct {
	ID                  string
	OrganizationID      string
	Name                string
	Type                string
	Slug                string
	Phone               string
	Email               string
	Address             string
	Commune             string
	District            string
	City                string
	Country             string
	LogoURL             string
	PrimaryCurrency     string
	AcceptedCurrencies  []string
	ExchangeRate        *float64
	Timezone            string
	PaymentMethods      []string
	OperationalFeatures []string
	Status              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	Role                string
	Permissions         []string
}

type EstablishmentMembership struct {
	ID              string
	UserID          string
	EstablishmentID string
	Role            string
	Permissions     []string
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	User            User
}

type ActivationKey struct {
	ID                string
	KeyHash           string
	OrganizationID    string
	AssignedEmail     string
	AssignedPhone     string
	AssignedRole      string
	Permissions       []string
	MaxUses           int
	UsedCount         int
	MaxEstablishments *int
	PlanID            string
	CheckoutID        string
	ExpiresAt         *time.Time
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type SubscriptionPlan struct {
	ID                  string
	Code                string
	Name                string
	Description         string
	PriceAmountMinor    int64
	Currency            string
	BillingPeriodMonths int
	MaxEstablishments   *int
	Status              string
	SortOrder           int
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type SubscriptionCheckout struct {
	ID                string
	PlanID            string
	AssignedEmail     string
	AssignedPhone     string
	PaymentMethod     string
	AmountMinor       int64
	Currency          string
	Status            string
	ProviderReference string
	ActivationKeyID   string
	PaidAt            *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Plan              SubscriptionPlan
}

type OrganizationSubscription struct {
	ID               string
	OrganizationID   string
	PlanID           string
	CheckoutID       string
	Status           string
	StartsAt         time.Time
	CurrentPeriodEnd time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Plan             SubscriptionPlan
}

type SubscriptionEntitlement struct {
	Subscription      *OrganizationSubscription
	Plan              *SubscriptionPlan
	Status            string
	MaxEstablishments *int
	ExpiresAt         *time.Time
}

func (entitlement SubscriptionEntitlement) IsActive(now time.Time) bool {
	if entitlement.Status == "LEGACY" {
		return true
	}
	return entitlement.Status == StatusActive && entitlement.ExpiresAt != nil && now.Before(*entitlement.ExpiresAt)
}

func (key ActivationKey) IsUsable(now time.Time) bool {
	return key.Status == StatusActive &&
		(key.ExpiresAt == nil || now.Before(*key.ExpiresAt)) &&
		key.UsedCount < key.MaxUses
}

type Registration struct {
	User                   User
	Organization           Organization
	OrganizationMembership OrganizationMembership
}

type EstablishmentAccess struct {
	Establishment Establishment
	Membership    EstablishmentMembership
	LegacyRoleID  string
}

func HasPermission(permissions []string, expected string) bool {
	for _, permission := range permissions {
		if permission == expected {
			return true
		}
	}
	return false
}

func PermissionsForRole(role string) []string {
	switch role {
	case RoleOwner:
		return append([]string(nil), ownerPermissions...)
	case RoleManager:
		return append([]string(nil), managerPermissions...)
	case RoleCashier:
		return []string{PermissionEstablishmentRead, PermissionOrderRead, PermissionOrderCreate, PermissionPaymentProcess, PermissionReportRead}
	case RoleStorekeeper:
		return []string{PermissionEstablishmentRead, PermissionStockManage}
	case RoleAccountant:
		return []string{PermissionEstablishmentRead, PermissionReportRead, PermissionPaymentProcess}
	default:
		return []string{PermissionEstablishmentRead, PermissionOrderRead, PermissionOrderCreate}
	}
}
