package service

import (
	"reflect"
	"testing"

	"qingzhou/server/internal/model"
)

func purchaseWorld(stock, price int) *model.World {
	return &model.World{
		Locations: []model.WorldLocation{{ShopItems: []model.ShopItem{{ID: "potion", Name: "Potion", Price: price, Stock: stock}}}},
		Player:    model.PlayerState{Gold: 100, Inventory: []string{"legacy x2"}},
	}
}

func TestExecuteBuyItemSuccessStockModes(t *testing.T) {
	for _, tc := range []struct {
		name             string
		stock, remaining int
	}{{"finite", 4, 2}, {"unlimited", -1, -1}} {
		t.Run(tc.name, func(t *testing.T) {
			w := purchaseWorld(tc.stock, 10)
			result, err := NewToolEngine().ExecuteBuyItem(w, "Potion", 2)
			if err != nil || !result.Success {
				t.Fatalf("purchase failed: result=%+v err=%v", result, err)
			}
			if w.Player.Gold != 80 || w.Player.InventoryItems[0].Name != "Potion" || w.Player.InventoryItems[0].Count != 2 {
				t.Fatalf("unexpected purchase state: %+v", w.Player)
			}
			if w.Locations[0].ShopItems[0].Stock != tc.remaining {
				t.Fatalf("stock=%d, want %d", w.Locations[0].ShopItems[0].Stock, tc.remaining)
			}
			if !reflect.DeepEqual(w.Player.Inventory, []string{"Potion x2"}) {
				t.Fatalf("legacy inventory unsynced: %v", w.Player.Inventory)
			}
		})
	}
}

func TestExecuteBuyItemFailuresDoNotMutateWorld(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	cases := []struct {
		name                string
		stock, price, count int
		inventory           []model.InventoryItem
		gold                int
	}{
		{"sold out", 0, 5, 1, nil, 100},
		{"insufficient stock", 1, 5, 2, nil, 100},
		{"invalid count zero", 5, 5, 0, nil, 100},
		{"invalid count negative", 5, 5, -2, nil, 100},
		{"multiplication overflow", -1, 2, maxInt, nil, maxInt},
		{"negative price", -1, -1, 1, nil, 100},
		{"invalid stock", -2, 1, 1, nil, 100},
		{"stack overflow", -1, 1, 1, []model.InventoryItem{{Name: "Potion", Count: maxInt}}, 100},
		{"unaffordable", -1, 101, 1, nil, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := purchaseWorld(tc.stock, tc.price)
			w.Player.Gold = tc.gold
			w.Player.InventoryItems = tc.inventory
			before := *w
			before.Locations = append([]model.WorldLocation(nil), w.Locations...)
			before.Locations[0].ShopItems = append([]model.ShopItem(nil), w.Locations[0].ShopItems...)
			before.Player.Inventory = append([]string(nil), w.Player.Inventory...)
			before.Player.InventoryItems = append([]model.InventoryItem(nil), w.Player.InventoryItems...)
			result, err := NewToolEngine().ExecuteBuyItem(w, "Potion", tc.count)
			if err != nil || result.Success {
				t.Fatalf("expected rejected purchase, result=%+v err=%v", result, err)
			}
			if !reflect.DeepEqual(w, &before) {
				t.Fatalf("failed purchase mutated world\nbefore: %#v\nafter:  %#v", &before, w)
			}
		})
	}
}
