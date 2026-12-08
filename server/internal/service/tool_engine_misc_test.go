package service

import (
	"testing"

	"qingzhou/server/internal/model"
)

func bankWorld() *model.World {
	return &model.World{
		Player: model.PlayerState{Name: "主角", Gold: 100, BankGold: 50},
	}
}

func TestBankTransferRoundTrip(t *testing.T) {
	te := NewToolEngine()
	w := bankWorld()

	res, err := te.ExecuteBankDeposit(w, 30)
	if err != nil || !res.Success {
		t.Fatalf("deposit failed: %+v %v", res, err)
	}
	if w.Player.Gold != 70 || w.Player.BankGold != 80 {
		t.Errorf("after deposit gold=%d bank=%d, want 70/80", w.Player.Gold, w.Player.BankGold)
	}

	res, err = te.ExecuteBankWithdraw(w, 80)
	if err != nil || !res.Success {
		t.Fatalf("withdraw failed: %+v %v", res, err)
	}
	if w.Player.Gold != 150 || w.Player.BankGold != 0 {
		t.Errorf("after withdraw gold=%d bank=%d, want 150/0", w.Player.Gold, w.Player.BankGold)
	}
}

func TestBankTransferRejectsInvalidAmounts(t *testing.T) {
	te := NewToolEngine()
	depositCases := []int{0, -10}
	withdrawCases := []int{0, -1, 100000}

	for _, amount := range depositCases {
		t.Run("deposit", func(t *testing.T) {
			w := bankWorld()
			res, err := te.ExecuteBankDeposit(w, amount)
			if err != nil || res.Success {
				t.Fatalf("expected failure, got %+v %v", res, err)
			}
			if w.Player.Gold != 100 || w.Player.BankGold != 50 {
				t.Errorf("failed transfer must not mutate world: gold=%d bank=%d", w.Player.Gold, w.Player.BankGold)
			}
		})
	}
	for _, amount := range withdrawCases {
		t.Run("withdraw", func(t *testing.T) {
			w := bankWorld()
			res, err := te.ExecuteBankWithdraw(w, amount)
			if err != nil || res.Success {
				t.Fatalf("expected failure, got %+v %v", res, err)
			}
			if w.Player.Gold != 100 || w.Player.BankGold != 50 {
				t.Errorf("failed transfer must not mutate world: gold=%d bank=%d", w.Player.Gold, w.Player.BankGold)
			}
		})
	}
}

func TestUseItemEffects(t *testing.T) {
	te := NewToolEngine()

	t.Run("heal caps at max hp", func(t *testing.T) {
		w := &model.World{Player: model.PlayerState{
			HP: 90, MaxHP: 100,
			InventoryItems: []model.InventoryItem{{ID: "p", Name: "药水", Count: 1, Effect: "heal:50"}},
		}}
		res, err := te.ExecuteUseItem(w, "药水")
		if err != nil || !res.Success {
			t.Fatalf("use failed: %+v %v", res, err)
		}
		if w.Player.HP != 100 {
			t.Errorf("hp should cap at 100, got %d", w.Player.HP)
		}
	})

	t.Run("missing item fails without mutation", func(t *testing.T) {
		w := &model.World{Player: model.PlayerState{
			HP: 50, MaxHP: 100,
			InventoryItems: []model.InventoryItem{{ID: "p", Name: "药水", Count: 1, Effect: "heal:50"}},
		}}
		res, err := te.ExecuteUseItem(w, "不存在的东西")
		if err != nil || res.Success {
			t.Fatalf("expected failure, got %+v %v", res, err)
		}
		if w.Player.HP != 50 {
			t.Errorf("hp must not change on failure, got %d", w.Player.HP)
		}
	})

	t.Run("legacy string inventory is migrated", func(t *testing.T) {
		w := &model.World{Player: model.PlayerState{
			Inventory: []string{"旧式药水"},
			InventoryItems: []model.InventoryItem{{ID: "legacy_potion", Name: "旧式药水", Count: 1, Effect: "heal:10"}},
		}}
		res, err := te.ExecuteUseItem(w, "旧式药水")
		if err != nil || !res.Success {
			t.Fatalf("use on legacy inventory failed: %+v %v", res, err)
		}
		if w.Player.HP != 10 {
			t.Errorf("legacy item should heal 10, hp=%d", w.Player.HP)
		}
	})
}
