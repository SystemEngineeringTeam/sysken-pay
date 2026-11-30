package purchase

import (
	"context"
	"errors"
	"sysken-pay-api/app/domain/derrors"
	"testing"
	"time"

	domainbalance "sysken-pay-api/app/domain/object/balance"
	domainitem "sysken-pay-api/app/domain/object/item"
	domainmember "sysken-pay-api/app/domain/object/member"
	domainpurchase "sysken-pay-api/app/domain/object/purchase"
)

// --- mocks ---

type mockPurchaseRepo struct {
	createFunc func(ctx context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error)
	cancelFunc func(ctx context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error)
}

func (m *mockPurchaseRepo) CreatePurchase(ctx context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
	return m.createFunc(ctx, p)
}

func (m *mockPurchaseRepo) CancelPurchase(ctx context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
	return m.cancelFunc(ctx, p)
}

type mockItemRepo struct {
	getByIDFunc      func(ctx context.Context, id int) (*domainitem.Item, error)
	getByJanCodeFunc func(ctx context.Context, janCode string) (*domainitem.Item, error)
	insertFunc       func(ctx context.Context, item *domainitem.Item) (*domainitem.Item, error)
	updateFunc       func(ctx context.Context, item *domainitem.Item) (*domainitem.Item, error)
	getAllFunc       func(ctx context.Context) ([]*domainitem.Item, error)
}

func (m *mockItemRepo) GetItemByID(ctx context.Context, id int) (*domainitem.Item, error) {
	return m.getByIDFunc(ctx, id)
}
func (m *mockItemRepo) GetItemByJanCode(ctx context.Context, janCode string) (*domainitem.Item, error) {
	return m.getByJanCodeFunc(ctx, janCode)
}
func (m *mockItemRepo) InsertItem(ctx context.Context, item *domainitem.Item) (*domainitem.Item, error) {
	return m.insertFunc(ctx, item)
}
func (m *mockItemRepo) UpdateItem(ctx context.Context, item *domainitem.Item) (*domainitem.Item, error) {
	return m.updateFunc(ctx, item)
}
func (m *mockItemRepo) GetAllItems(ctx context.Context, includeDisabled bool) ([]*domainitem.Item, error) {
	return m.getAllFunc(ctx)
}
func (m *mockItemRepo) SetItemDisabled(ctx context.Context, janCode string, disabled bool) (bool, bool, error) {
	return false, false, nil
}

type mockBalanceRepo struct {
	getBalanceFunc         func(ctx context.Context, userID string) (*domainbalance.Balance, error)
	getPurchaseHistoryFunc func(ctx context.Context, userID string, limit, offset int) ([]*domainbalance.PurchaseHistory, int, int, error)
}

func (m *mockBalanceRepo) GetBalance(ctx context.Context, userID string) (*domainbalance.Balance, error) {
	return m.getBalanceFunc(ctx, userID)
}
func (m *mockBalanceRepo) GetPurchaseHistories(ctx context.Context, userID string, limit, offset int) ([]*domainbalance.PurchaseHistory, int, int, error) {
	return m.getPurchaseHistoryFunc(ctx, userID, limit, offset)
}

// mockMemberRepo は購入する人の状態だけを返す
type mockMemberRepo struct {
	status domainmember.Status
	found  bool
}

func (m *mockMemberRepo) ListMembers(context.Context) ([]*domainmember.Summary, error) {
	return nil, nil
}
func (m *mockMemberRepo) LockMember(context.Context, string) (domainmember.Status, bool, error) {
	return m.status, m.found, nil
}
func (m *mockMemberRepo) Stop(context.Context, string) error               { return nil }
func (m *mockMemberRepo) Resume(context.Context, string) error             { return nil }
func (m *mockMemberRepo) InsertRefund(context.Context, string, int) error  { return nil }
func (m *mockMemberRepo) IsHidden(context.Context, string) (bool, error)   { return false, nil }
func (m *mockMemberRepo) Hide(context.Context, string) error               { return nil }
func (m *mockMemberRepo) Unhide(context.Context, string) error             { return nil }
func (m *mockMemberRepo) HasHistory(context.Context, string) (bool, error) { return false, nil }
func (m *mockMemberRepo) Delete(context.Context, string) error             { return nil }

func activeMember() *mockMemberRepo {
	return &mockMemberRepo{status: domainmember.StatusActive, found: true}
}

type mockTxManager struct{}

func (m *mockTxManager) Do(ctx context.Context, f func(ctx context.Context) error) error {
	return f(ctx)
}

// helper: valid item for tests (price=200)
func newTestItem(price int) *domainitem.Item {
	i, _ := domainitem.NewItem("4901234567894", "テスト商品", price)
	return i
}

// helper: valid balance
func newTestBalance(userID string, balance int) *domainbalance.Balance {
	b, _ := domainbalance.NewBalance(userID, balance)
	return b
}

// --- CreatePurchase ---

func TestCreatePurchase_Success(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 2}}

	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			return newTestItem(200), nil
		},
	}
	balanceRepo := &mockBalanceRepo{
		getBalanceFunc: func(_ context.Context, userID string) (*domainbalance.Balance, error) {
			return newTestBalance(userID, 1000), nil // 残高1000円 >= 合計400円
		},
	}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			return p, nil
		},
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	result, err := uc.CreatePurchase(context.Background(), "user-1", inputs)
	if err != nil {
		t.Fatalf("CreatePurchase should succeed: %v", err)
	}
	if result.UserID() != "user-1" {
		t.Errorf("UserID() = %s, want user-1", result.UserID())
	}
}

func TestCreatePurchase_InsufficientBalance(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 5}}

	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			return newTestItem(300), nil // 合計1500円
		},
	}
	balanceRepo := &mockBalanceRepo{
		getBalanceFunc: func(_ context.Context, userID string) (*domainbalance.Balance, error) {
			return newTestBalance(userID, 1000), nil // 残高1000円 < 1500円
		},
	}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, _ *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			t.Error("残高不足なのに購入が記録された")
			return nil, nil
		},
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	_, err := uc.CreatePurchase(context.Background(), "user-1", inputs)
	if err == nil {
		t.Fatal("CreatePurchase should fail with insufficient balance")
	}
	if !errors.Is(err, ErrInsufficientBalance) {
		t.Errorf("error should be ErrInsufficientBalance: %v", err)
	}
}

func TestCreatePurchase_EmptyUserID(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			return newTestItem(100), nil
		},
	}
	balanceRepo := &mockBalanceRepo{}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "", inputs); err == nil {
		t.Error("CreatePurchase with empty userID should fail")
	}
}

func TestCreatePurchase_EmptyItems(t *testing.T) {
	itemRepo := &mockItemRepo{}
	balanceRepo := &mockBalanceRepo{}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", []PurchaseItemInput{}); err == nil {
		t.Error("CreatePurchase with empty items should fail")
	}
}

func TestCreatePurchase_InvalidItemID(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 0, Quantity: 1}}
	itemRepo := &mockItemRepo{}
	balanceRepo := &mockBalanceRepo{}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); err == nil {
		t.Error("CreatePurchase with itemID=0 should fail")
	}
}

func TestCreatePurchase_ItemRepoError(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			return nil, errors.New("item not found")
		},
	}
	balanceRepo := &mockBalanceRepo{}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); err == nil {
		t.Error("CreatePurchase should propagate item repo error")
	}
}

// リポジトリが商品なし(nil, nil)を返した場合、nil参照でpanic(500)せず
// ErrItemNotFound を返すこと（ハンドラ側で404にマッピングされる）
func TestCreatePurchase_ItemNotFound(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 999, Quantity: 1}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, _ int) (*domainitem.Item, error) {
			return nil, nil
		},
	}
	balanceRepo := &mockBalanceRepo{}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("CreatePurchase with missing item should return ErrItemNotFound, got: %v", err)
	}
}

// 無効の商品は、リポジトリが返してきても買えない（お金は動かず、購入も保存されない）
func TestCreatePurchase_DisabledItemRefused(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	disabled := newTestItem(100)
	if err := disabled.SetDisabledAt(time.Now()); err != nil {
		t.Fatal(err)
	}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, _ int) (*domainitem.Item, error) { return disabled, nil },
	}
	balanceRepo := &mockBalanceRepo{}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(context.Context, *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			t.Error("無効の商品なのに購入が保存された")
			return nil, nil
		},
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("CreatePurchase with disabled item should return ErrItemNotFound, got: %v", err)
	}
}

func TestCreatePurchase_PurchaseRepoError(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			return newTestItem(100), nil
		},
	}
	balanceRepo := &mockBalanceRepo{
		getBalanceFunc: func(_ context.Context, userID string) (*domainbalance.Balance, error) {
			return newTestBalance(userID, 500), nil
		},
	}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			return nil, errors.New("db error")
		},
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); err == nil {
		t.Error("CreatePurchase should propagate purchase repo error")
	}
}

func TestCreatePurchase_BalanceExactlyEnough(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 5}} // 5 * 200 = 1000

	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			return newTestItem(200), nil
		},
	}
	balanceRepo := &mockBalanceRepo{
		getBalanceFunc: func(_ context.Context, userID string) (*domainbalance.Balance, error) {
			return newTestBalance(userID, 1000), nil // 残高1000円 == 合計1000円
		},
	}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			return p, nil
		},
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); err != nil {
		t.Errorf("CreatePurchase with exact balance should succeed: %v", err)
	}
}

// --- CancelPurchase ---

func TestCancelPurchase_Success(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	purchaseRepo := &mockPurchaseRepo{
		cancelFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			return p, nil
		},
	}

	uc := NewCancelPurchaseUseCase(purchaseRepo)
	result, err := uc.CancelPurchase(context.Background(), "user-1", inputs)
	if err != nil {
		t.Fatalf("CancelPurchase should succeed: %v", err)
	}
	if result.UserID() != "user-1" {
		t.Errorf("UserID() = %s, want user-1", result.UserID())
	}
}

func TestCancelPurchase_EmptyUserID(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCancelPurchaseUseCase(purchaseRepo)
	if _, err := uc.CancelPurchase(context.Background(), "", inputs); err == nil {
		t.Error("CancelPurchase with empty userID should fail")
	}
}

func TestCancelPurchase_EmptyItems(t *testing.T) {
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCancelPurchaseUseCase(purchaseRepo)
	if _, err := uc.CancelPurchase(context.Background(), "user-1", []PurchaseItemInput{}); err == nil {
		t.Error("CancelPurchase with empty items should fail")
	}
}

func TestCancelPurchase_InvalidItemID(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: -1, Quantity: 1}}
	purchaseRepo := &mockPurchaseRepo{}

	uc := NewCancelPurchaseUseCase(purchaseRepo)
	if _, err := uc.CancelPurchase(context.Background(), "user-1", inputs); err == nil {
		t.Error("CancelPurchase with invalid itemID should fail")
	}
}

func TestCancelPurchase_RepoError(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	purchaseRepo := &mockPurchaseRepo{
		cancelFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			return nil, errors.New("db error")
		},
	}

	uc := NewCancelPurchaseUseCase(purchaseRepo)
	if _, err := uc.CancelPurchase(context.Background(), "user-1", inputs); err == nil {
		t.Error("CancelPurchase should propagate repo error")
	}
}

func TestCreatePurchase_StoppedOrMissingUser(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: 1}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) { return newTestItem(200), nil },
	}
	balanceRepo := &mockBalanceRepo{
		getBalanceFunc: func(_ context.Context, userID string) (*domainbalance.Balance, error) {
			return newTestBalance(userID, 1000), nil
		},
	}
	called := false
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			called = true
			return p, nil
		},
	}
	for name, tc := range map[string]struct {
		m    *mockMemberRepo
		want error
	}{
		"利用停止した人": {&mockMemberRepo{status: domainmember.StatusStopped, found: true}, ErrUserStopped},
		"いない人":    {&mockMemberRepo{found: false}, ErrUserNotFound},
	} {
		m := tc.m
		uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, m, &mockTxManager{})
		if _, err := uc.CreatePurchase(context.Background(), "22K01234", inputs); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", name, err, tc.want)
		}
	}
	if called {
		t.Error("利用停止した人・いない人の購入を保存した")
	}
}

// 1つの商品の数量が上限（99）を超えたら、残高や商品を調べる前に不正な入力として断る
func TestCreatePurchase_QuantityOverMax(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: MaxQuantity + 1}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) {
			t.Error("商品を調べる前に断るはず")
			return newTestItem(1), nil
		},
	}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) {
			t.Error("購入は作られないはず")
			return p, nil
		},
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, &mockBalanceRepo{}, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); !errors.Is(err, derrors.ErrInvalidInput) {
		t.Errorf("quantity over max should return ErrInvalidInput, got: %v", err)
	}
}

func TestCreatePurchase_QuantityAtMax(t *testing.T) {
	inputs := []PurchaseItemInput{{ItemID: 1, Quantity: MaxQuantity}}
	itemRepo := &mockItemRepo{
		getByIDFunc: func(_ context.Context, id int) (*domainitem.Item, error) { return newTestItem(10), nil },
	}
	balanceRepo := &mockBalanceRepo{
		getBalanceFunc: func(_ context.Context, userID string) (*domainbalance.Balance, error) {
			return newTestBalance(userID, 10000), nil
		},
	}
	purchaseRepo := &mockPurchaseRepo{
		createFunc: func(_ context.Context, p *domainpurchase.Purchase) (*domainpurchase.Purchase, error) { return p, nil },
	}

	uc := NewCreatePurchaseUseCase(purchaseRepo, itemRepo, balanceRepo, activeMember(), &mockTxManager{})
	if _, err := uc.CreatePurchase(context.Background(), "user-1", inputs); err != nil {
		t.Fatalf("quantity=%d should succeed: %v", MaxQuantity, err)
	}
}
