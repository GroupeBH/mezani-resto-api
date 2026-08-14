package accounts

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type testIDs struct {
	mu   sync.Mutex
	next int
}

func (ids *testIDs) New(prefix string) string {
	ids.mu.Lock()
	defer ids.mu.Unlock()
	ids.next++
	return fmt.Sprintf("%s_%d", prefix, ids.next)
}

type testHasher struct{}

func (testHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (testHasher) Compare(hash, password string) error {
	if hash != "hash:"+password {
		return errors.New("mismatch")
	}
	return nil
}

type accountFixture struct {
	repository *MemoryRepository
	service    *Service
	now        time.Time
}

func newAccountFixture() accountFixture {
	repository := NewMemoryRepository()
	service := NewService(repository, &testIDs{}, testHasher{})
	now := time.Date(2026, 8, 4, 10, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	return accountFixture{repository: repository, service: service, now: now}
}

func (fixture accountFixture) issueKey(t *testing.T, input IssueActivationKeyInput) IssuedActivationKey {
	t.Helper()
	issued, err := fixture.service.IssueActivationKey(context.Background(), input)
	if err != nil {
		t.Fatalf("issue key: %v", err)
	}
	return issued
}

func (fixture accountFixture) register(t *testing.T, key, identity string) Registration {
	t.Helper()
	registration, err := fixture.service.Register(context.Background(), RegisterInput{
		Key: key, Name: "Owner Test", Email: identity, Phone: "+243" + identity, Password: "password-123", OrganizationName: "Groupe Test",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return registration
}

func createInput(name string) CreateEstablishmentInput {
	return CreateEstablishmentInput{Name: name, Type: "RESTAURANT", City: "Kinshasa", Country: "CD", PrimaryCurrency: "CDF"}
}

func intPtr(value int) *int {
	return &value
}

func TestValidActivationKeyRegistersOwner(t *testing.T) {
	fixture := newAccountFixture()
	issued := fixture.issueKey(t, IssueActivationKeyInput{AssignedEmail: "owner@example.com", MaxUses: 1})
	registration := fixture.register(t, issued.Key, "owner@example.com")
	if registration.OrganizationMembership.Role != RoleOwner {
		t.Fatalf("expected OWNER, got %s", registration.OrganizationMembership.Role)
	}
	if !HasPermission(registration.OrganizationMembership.Permissions, PermissionEstablishmentCreate) {
		t.Fatal("owner should receive establishment:create")
	}
}

func TestInvalidActivationKeyIsRejected(t *testing.T) {
	fixture := newAccountFixture()
	_, err := fixture.service.Register(context.Background(), RegisterInput{Key: "unknown", Name: "Owner", Email: "owner@example.com", Password: "password-123"})
	if !errors.Is(err, ErrActivationKeyInvalid) {
		t.Fatalf("expected invalid key, got %v", err)
	}
}

func TestExpiredActivationKeyIsRejected(t *testing.T) {
	fixture := newAccountFixture()
	expiresAt := fixture.now.Add(-time.Minute)
	issued := fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1, ExpiresAt: &expiresAt})
	_, err := fixture.service.Register(context.Background(), RegisterInput{Key: issued.Key, Name: "Owner", Email: "owner@example.com", Password: "password-123"})
	if !errors.Is(err, ErrActivationKeyExpired) {
		t.Fatalf("expected expired key, got %v", err)
	}
}

func TestRevokedActivationKeyIsRejected(t *testing.T) {
	fixture := newAccountFixture()
	issued := fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1})
	if err := fixture.service.RevokeActivationKey(context.Background(), issued.ActivationKey.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	_, err := fixture.service.Register(context.Background(), RegisterInput{Key: issued.Key, Name: "Owner", Email: "owner@example.com", Password: "password-123"})
	if !errors.Is(err, ErrActivationKeyRevoked) {
		t.Fatalf("expected revoked key, got %v", err)
	}
}

func TestActivationKeyUsageLimitIsEnforced(t *testing.T) {
	fixture := newAccountFixture()
	issued := fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1})
	fixture.register(t, issued.Key, "first@example.com")
	_, err := fixture.service.Register(context.Background(), RegisterInput{Key: issued.Key, Name: "Second", Email: "second@example.com", Password: "password-123"})
	if !errors.Is(err, ErrActivationKeyUsed) {
		t.Fatalf("expected used key, got %v", err)
	}
}

func TestUnassignedActivationKeyCannotTakeOverExistingIdentity(t *testing.T) {
	fixture := newAccountFixture()
	assigned := fixture.issueKey(t, IssueActivationKeyInput{AssignedEmail: "owner@example.com", MaxUses: 1})
	fixture.register(t, assigned.Key, "owner@example.com")
	unassigned := fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1})
	_, err := fixture.service.Register(context.Background(), RegisterInput{Key: unassigned.Key, Name: "Attacker", Email: "owner@example.com", Password: "new-password"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected existing identity conflict, got %v", err)
	}
}

func TestOwnerCanCreateSeveralEstablishments(t *testing.T) {
	fixture := newAccountFixture()
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "owner@example.com")
	for _, name := range []string{"Premier", "Second"} {
		if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput(name)); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}
	items, err := fixture.service.ListEstablishments(context.Background(), owner.User.ID, owner.Organization.ID)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected two establishments, got %d, err=%v", len(items), err)
	}
}

func TestEstablishmentLimitIsEnforced(t *testing.T) {
	fixture := newAccountFixture()
	limit := 1
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1, MaxEstablishments: &limit}).Key, "owner@example.com")
	if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Premier")); err != nil {
		t.Fatalf("first: %v", err)
	}
	_, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Second"))
	if !errors.Is(err, ErrEstablishmentLimitReached) {
		t.Fatalf("expected limit, got %v", err)
	}
}

func TestManagerNeedsExplicitCreatePermission(t *testing.T) {
	fixture := newAccountFixture()
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "owner@example.com")
	managerKey := fixture.issueKey(t, IssueActivationKeyInput{OrganizationID: owner.Organization.ID, AssignedRole: RoleManager, AssignedEmail: "manager@example.com", MaxUses: 1})
	manager := fixture.register(t, managerKey.Key, "manager@example.com")
	_, err := fixture.service.CreateEstablishment(context.Background(), manager.User.ID, owner.Organization.ID, createInput("Interdit"))
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestManagerWithExplicitPermissionCanCreate(t *testing.T) {
	fixture := newAccountFixture()
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "owner@example.com")
	permissions := append(PermissionsForRole(RoleManager), PermissionEstablishmentCreate)
	managerKey := fixture.issueKey(t, IssueActivationKeyInput{OrganizationID: owner.Organization.ID, AssignedRole: RoleManager, AssignedEmail: "manager@example.com", Permissions: permissions, MaxUses: 1})
	manager := fixture.register(t, managerKey.Key, "manager@example.com")
	created, err := fixture.service.CreateEstablishment(context.Background(), manager.User.ID, owner.Organization.ID, createInput("Autorise"))
	if err != nil {
		t.Fatalf("manager create: %v", err)
	}
	if created.Role != RoleManager {
		t.Fatalf("expected manager membership, got %s", created.Role)
	}
}

func TestManagerCannotGrantPermissionsTheyDoNotHave(t *testing.T) {
	fixture := newAccountFixture()
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "owner@example.com")
	establishment, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Main"))
	if err != nil {
		t.Fatal(err)
	}
	manager, err := fixture.service.AddMember(context.Background(), owner.User.ID, owner.Organization.ID, establishment.ID, AddMemberInput{
		Email: "manager@example.com", Role: RoleManager,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = fixture.service.AddMember(context.Background(), manager.UserID, owner.Organization.ID, establishment.ID, AddMemberInput{
		Email: "escalated@example.com", Role: RoleManager,
		Permissions: append(PermissionsForRole(RoleManager), PermissionEstablishmentArchive),
	})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected permission escalation refusal, got %v", err)
	}
}

func TestEstablishmentsAreIsolatedAcrossOrganizations(t *testing.T) {
	fixture := newAccountFixture()
	ownerA := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "a@example.com")
	ownerB := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "b@example.com")
	establishmentA, err := fixture.service.CreateEstablishment(context.Background(), ownerA.User.ID, ownerA.Organization.ID, createInput("A"))
	if err != nil {
		t.Fatal(err)
	}
	establishmentB, err := fixture.service.CreateEstablishment(context.Background(), ownerB.User.ID, ownerB.Organization.ID, createInput("B"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.service.AuthorizeEstablishment(context.Background(), ownerA.User.ID, ownerA.Organization.ID, establishmentB.ID, PermissionEstablishmentRead); err == nil {
		t.Fatal("forged establishment id should be rejected")
	}
	items, err := fixture.service.ListEstablishments(context.Background(), ownerA.User.ID, ownerA.Organization.ID)
	if err != nil || len(items) != 1 || items[0].ID != establishmentA.ID {
		t.Fatalf("unexpected isolated list: %+v, err=%v", items, err)
	}
	if _, err := fixture.service.AuthorizeEstablishment(context.Background(), ownerA.User.ID, ownerA.Organization.ID, establishmentA.ID, PermissionEstablishmentRead); err != nil {
		t.Fatalf("own establishment denied: %v", err)
	}
	itemsAgain, _ := fixture.service.ListEstablishments(context.Background(), ownerA.User.ID, ownerA.Organization.ID)
	if len(itemsAgain) != 1 {
		t.Fatal("changing access context must not mutate memberships")
	}
}

func TestPlatformCanSuspendOrganizationAndSetLimit(t *testing.T) {
	fixture := newAccountFixture()
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1}).Key, "owner@example.com")
	establishment, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Before suspension"))
	if err != nil {
		t.Fatalf("create before suspension: %v", err)
	}
	limit := 3
	status := StatusSuspended
	organization, err := fixture.service.UpdateOrganization(context.Background(), owner.Organization.ID, UpdateOrganizationInput{
		Status: &status, MaxEstablishments: &limit,
	})
	if err != nil {
		t.Fatalf("update organization: %v", err)
	}
	if organization.Status != StatusSuspended || organization.MaxEstablishments == nil || *organization.MaxEstablishments != limit {
		t.Fatalf("unexpected organization update: %+v", organization)
	}
	_, err = fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Blocked"))
	if !errors.Is(err, ErrOrganizationSuspended) {
		t.Fatalf("expected suspended organization refusal, got %v", err)
	}
	_, err = fixture.service.AuthorizeEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, establishment.ID, PermissionEstablishmentRead)
	if !errors.Is(err, ErrOrganizationSuspended) {
		t.Fatalf("expected suspended workspace refusal, got %v", err)
	}
}

func TestPaidPlanIssuesKeyAndControlsEstablishmentQuota(t *testing.T) {
	fixture := newAccountFixture()
	plan, err := fixture.service.CreateSubscriptionPlan(context.Background(), CreateSubscriptionPlanInput{
		Code: "GROWTH", Name: "Croissance", PriceAmountMinor: 3500, Currency: "USD",
		BillingPeriodMonths: 1, MaxEstablishments: intPtr(2), Status: StatusActive,
	})
	if err != nil {
		t.Fatalf("create plan: %v", err)
	}
	checkout, err := fixture.service.CreateSubscriptionCheckout(context.Background(), CreateSubscriptionCheckoutInput{
		PlanID: plan.ID, Email: "paid@example.com", PaymentMethod: "mobile_money",
	})
	if err != nil {
		t.Fatalf("create checkout: %v", err)
	}
	if checkout.Status != StatusPending || checkout.ActivationKeyID != "" {
		t.Fatalf("checkout must remain pending without a key: %+v", checkout)
	}
	confirmed, err := fixture.service.ConfirmSubscriptionCheckout(context.Background(), checkout.ID, ConfirmSubscriptionCheckoutInput{ProviderReference: "provider-paid-001"})
	if err != nil {
		t.Fatalf("confirm checkout: %v", err)
	}
	if confirmed.Key.Key == "" || confirmed.Checkout.Status != StatusPaid {
		t.Fatalf("expected paid checkout and one-time key: %+v", confirmed)
	}
	owner := fixture.register(t, confirmed.Key.Key, "paid@example.com")
	entitlement, err := fixture.service.CurrentSubscription(context.Background(), owner.User.ID, owner.Organization.ID)
	if err != nil {
		t.Fatalf("current subscription: %v", err)
	}
	if entitlement.Plan == nil || entitlement.Plan.ID != plan.ID || entitlement.MaxEstablishments == nil || *entitlement.MaxEstablishments != 2 {
		t.Fatalf("unexpected paid entitlement: %+v", entitlement)
	}
	for _, name := range []string{"Premier", "Second"} {
		if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput(name)); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}
	if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Third")); !errors.Is(err, ErrEstablishmentLimitReached) {
		t.Fatalf("expected paid plan quota, got %v", err)
	}
}

func TestExistingOwnerRedeemsPaidKeyToIncreaseQuota(t *testing.T) {
	fixture := newAccountFixture()
	initialLimit := 1
	owner := fixture.register(t, fixture.issueKey(t, IssueActivationKeyInput{MaxUses: 1, MaxEstablishments: &initialLimit}).Key, "owner@example.com")
	if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Initial")); err != nil {
		t.Fatal(err)
	}
	plan, err := fixture.service.CreateSubscriptionPlan(context.Background(), CreateSubscriptionPlanInput{
		Code: "NETWORK", Name: "RÃƒÂ©seau", PriceAmountMinor: 7500, Currency: "USD",
		BillingPeriodMonths: 1, MaxEstablishments: intPtr(3), Status: StatusActive,
	})
	if err != nil {
		t.Fatal(err)
	}
	checkout, err := fixture.service.CreateSubscriptionCheckout(context.Background(), CreateSubscriptionCheckoutInput{
		PlanID: plan.ID, Email: owner.User.Email, PaymentMethod: "card",
	})
	if err != nil {
		t.Fatal(err)
	}
	confirmed, err := fixture.service.ConfirmSubscriptionCheckout(context.Background(), checkout.ID, ConfirmSubscriptionCheckoutInput{ProviderReference: "provider-upgrade-001"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.service.ActivateSubscription(context.Background(), owner.User.ID, owner.Organization.ID, owner.User.Email, owner.User.Phone, confirmed.Key.Key); err != nil {
		t.Fatalf("activate paid plan: %v", err)
	}
	if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Second")); err != nil {
		t.Fatalf("new quota should allow another establishment: %v", err)
	}
	if _, err := fixture.service.ConfirmSubscriptionCheckout(context.Background(), checkout.ID, ConfirmSubscriptionCheckoutInput{ProviderReference: "provider-duplicate"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("payment confirmation must be idempotently protected, got %v", err)
	}
}

func TestExpiredSubscriptionBlocksNewEstablishment(t *testing.T) {
	fixture := newAccountFixture()
	plan, err := fixture.service.CreateSubscriptionPlan(context.Background(), CreateSubscriptionPlanInput{
		Code: "MONTHLY", Name: "Mensuel", PriceAmountMinor: 2000, Currency: "USD",
		BillingPeriodMonths: 1, MaxEstablishments: intPtr(2), Status: StatusActive,
	})
	if err != nil {
		t.Fatal(err)
	}
	checkout, err := fixture.service.CreateSubscriptionCheckout(context.Background(), CreateSubscriptionCheckoutInput{PlanID: plan.ID, Email: "expiry@example.com", PaymentMethod: "mobile_money"})
	if err != nil {
		t.Fatal(err)
	}
	confirmed, err := fixture.service.ConfirmSubscriptionCheckout(context.Background(), checkout.ID, ConfirmSubscriptionCheckoutInput{ProviderReference: "provider-expiry"})
	if err != nil {
		t.Fatal(err)
	}
	owner := fixture.register(t, confirmed.Key.Key, "expiry@example.com")
	future := fixture.now.AddDate(0, 2, 0)
	fixture.service.now = func() time.Time { return future }
	_, err = fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput("Expired"))
	if !errors.Is(err, ErrSubscriptionInactive) {
		t.Fatalf("expected expired subscription refusal, got %v", err)
	}
}

func TestUnlimitedPaidPlanAllowsManyEstablishments(t *testing.T) {
	fixture := newAccountFixture()
	plan, err := fixture.service.CreateSubscriptionPlan(context.Background(), CreateSubscriptionPlanInput{
		Code: "PRO_UNLIMITED_TEST", Name: "MEZANI Pro Test", PriceAmountMinor: 10000, Currency: "USD",
		BillingPeriodMonths: 1, MaxEstablishments: nil, Status: StatusActive,
	})
	if err != nil {
		t.Fatalf("create unlimited plan: %v", err)
	}
	checkout, err := fixture.service.CreateSubscriptionCheckout(context.Background(), CreateSubscriptionCheckoutInput{
		PlanID: plan.ID, Email: "pro@example.com", PaymentMethod: "card",
	})
	if err != nil {
		t.Fatalf("create checkout: %v", err)
	}
	confirmed, err := fixture.service.ConfirmSubscriptionCheckout(context.Background(), checkout.ID, ConfirmSubscriptionCheckoutInput{ProviderReference: "provider-pro-unlimited"})
	if err != nil {
		t.Fatalf("confirm checkout: %v", err)
	}
	if confirmed.Key.ActivationKey.MaxEstablishments != nil {
		t.Fatalf("unlimited activation key must not carry a quota: %+v", confirmed.Key.ActivationKey.MaxEstablishments)
	}
	owner := fixture.register(t, confirmed.Key.Key, "pro@example.com")
	entitlement, err := fixture.service.CurrentSubscription(context.Background(), owner.User.ID, owner.Organization.ID)
	if err != nil {
		t.Fatalf("current subscription: %v", err)
	}
	if entitlement.MaxEstablishments != nil {
		t.Fatalf("unlimited entitlement must use nil quota, got %v", *entitlement.MaxEstablishments)
	}
	for index := 1; index <= 5; index++ {
		if _, err := fixture.service.CreateEstablishment(context.Background(), owner.User.ID, owner.Organization.ID, createInput(fmt.Sprintf("Pro Site %d", index))); err != nil {
			t.Fatalf("unlimited plan should allow site %d: %v", index, err)
		}
	}
}
