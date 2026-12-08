package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"qingzhou/server/internal/model"
	"qingzhou/server/internal/storage"

	"github.com/gin-gonic/gin"
)

// newToolTestStack builds a temp-dir store + handler with a small open world:
// player carries a healing potion and a sword, a shop sells "麦酒" (stock 3).
func newToolTestStack(t *testing.T) (*storage.Storage, *Handler, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	store, err := storage.NewStorage(filepath.Join(t.TempDir(), "qingzhou.db"))
	if err != nil {
		t.Fatal(err)
	}
	world := &model.World{
		ID:              "tool-world",
		Title:           "测试大世界",
		CurrentLocation: "老橡木酒馆",
		Player: model.PlayerState{
			Name:           "主角",
			HP:             80,
			MaxHP:          100,
			Gold:           500,
			InventoryItems: []model.InventoryItem{
				{ID: "item_potion", Name: "治疗药水", Count: 2, Type: "consumable", Price: 30, Effect: "heal:40"},
				{ID: "item_sword", Name: "精钢短剑", Count: 2, Type: "weapon", Price: 120},
			},
		},
		Locations: []model.WorldLocation{
			{
				Name: "老橡木酒馆",
				ShopItems: []model.ShopItem{
					{ID: "shop_beer", Name: "麦酒", Price: 15, Stock: 3, Type: "consumable", Merchant: "麦格老板"},
				},
				HasBank: true,
			},
		},
	}
	if err := store.SaveWorld(world); err != nil {
		t.Fatal(err)
	}
	return store, NewHandler(store, t.TempDir()), world.ID
}

func doJSON(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeData(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return data
}

func TestWorldToolEndpoints(t *testing.T) {
	store, h, worldID := newToolTestStack(t)
	router := gin.New()
	router.POST("/api/v1/worlds/:id/inventory/use", h.UseInventoryItem)
	router.POST("/api/v1/worlds/:id/inventory/drop", h.DropInventoryItem)
	router.POST("/api/v1/worlds/:id/shop/buy", h.BuyShopItem)
	router.POST("/api/v1/worlds/:id/shop/sell", h.SellShopItem)
	router.POST("/api/v1/worlds/:id/bank/deposit", h.BankDeposit)
	router.POST("/api/v1/worlds/:id/bank/withdraw", h.BankWithdraw)

	// --- Use item: heals HP 80 -> capped at 100 ---
	rec := doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/inventory/use", `{"item_name":"治疗药水"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("use item status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, _ := store.GetWorld(worldID)
	if got.Player.HP != 100 {
		t.Errorf("heal should cap HP at max, got %d", got.Player.HP)
	}

	// --- Use item: missing item -> 400 with message ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/inventory/use", `{"item_name":"火箭筒"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing item should be 400, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("并没有")) {
		t.Errorf("expected failure message, got %s", rec.Body.String())
	}

	// --- Use item: missing payload -> 400 ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/inventory/use", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty payload should be 400, got %d", rec.Code)
	}

	// --- Use item: unknown world -> 404 ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/nope/inventory/use", `{"item_name":"治疗药水"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown world should be 404, got %d", rec.Code)
	}

	// --- Drop item ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/inventory/drop", `{"item_name":"治疗药水","count":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("drop status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, _ = store.GetWorld(worldID)
	if len(got.Player.InventoryItems) != 1 || got.Player.InventoryItems[0].Name != "精钢短剑" {
		t.Errorf("drop should remove potion, inventory=%+v", got.Player.InventoryItems)
	}

	// --- Drop item: count defaults to 1 when omitted/invalid ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/inventory/drop", `{"item_name":"精钢短剑","count":0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("drop with count=0 should default to 1 and succeed, got %d body=%s", rec.Code, rec.Body.String())
	}
	got, _ = store.GetWorld(worldID)
	if len(got.Player.InventoryItems) != 1 || got.Player.InventoryItems[0].Name != "精钢短剑" || got.Player.InventoryItems[0].Count != 1 {
		t.Errorf("drop should reduce sword count to 1, inventory=%+v", got.Player.InventoryItems)
	}

	// --- Buy item: 15 gold each, stock 3 ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/shop/buy", `{"item_name":"麦酒","count":2}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("buy status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, _ = store.GetWorld(worldID)
	if got.Player.Gold != 470 {
		t.Errorf("gold should be 470 after buying 2x15, got %d", got.Player.Gold)
	}
	if got.Locations[0].ShopItems[0].Stock != 1 {
		t.Errorf("stock should be 1 after buying 2, got %d", got.Locations[0].ShopItems[0].Stock)
	}

	// --- Buy item: insufficient funds -> 400 ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/shop/buy", `{"item_name":"麦酒","count":999}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("overspending should be 400, got %d", rec.Code)
	}

	// --- Buy item: stock exhausted -> 400 ---
	for i := 0; i < 2; i++ {
		doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/shop/buy", `{"item_name":"麦酒","count":1}`)
	}
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/shop/buy", `{"item_name":"麦酒","count":1}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("stock-exhausted buy should be 400, got %d body=%s", rec.Code, rec.Body.String())
	}

	// --- Sell item: 120 / 2 = 60 gold back ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/shop/sell", `{"item_name":"精钢短剑","count":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("sell status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, _ = store.GetWorld(worldID)
	if got.Player.Gold != 515 { // 455 + 60
		t.Errorf("gold should be 515 after selling sword, got %d", got.Player.Gold)
	}
	for _, item := range got.Player.InventoryItems {
		if item.Name == "精钢短剑" {
			t.Errorf("sword should be removed from inventory, got %+v", got.Player.InventoryItems)
		}
	}

	// --- Sell item: nothing to sell -> 400 ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/shop/sell", `{"item_name":"精钢短剑"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("selling missing item should be 400, got %d", rec.Code)
	}

	// --- Bank deposit / withdraw round-trip ---
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/bank/deposit", `{"amount":200}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("deposit status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, _ = store.GetWorld(worldID)
	if got.Player.Gold != 315 || got.Player.BankGold != 200 {
		t.Errorf("after deposit gold=%d bank=%d, want 315/200", got.Player.Gold, got.Player.BankGold)
	}

	rec = doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/bank/withdraw", `{"amount":200}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("withdraw status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, _ = store.GetWorld(worldID)
	if got.Player.Gold != 515 || got.Player.BankGold != 0 {
		t.Errorf("after withdraw gold=%d bank=%d, want 515/0", got.Player.Gold, got.Player.BankGold)
	}

	// --- Invalid amounts -> 400 ---
	if rec := doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/bank/deposit", `{"amount":0}`); rec.Code != http.StatusBadRequest {
		t.Errorf("zero deposit should be 400, got %d", rec.Code)
	}
	if rec := doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/bank/deposit", `{"amount":-5}`); rec.Code != http.StatusBadRequest {
		t.Errorf("negative deposit should be 400, got %d", rec.Code)
	}
	if rec := doJSON(router, http.MethodPost, "/api/v1/worlds/"+worldID+"/bank/withdraw", `{"amount":100000}`); rec.Code != http.StatusBadRequest {
		t.Errorf("overdraft withdraw should be 400, got %d", rec.Code)
	}
}

func TestWorldCRUDHandlers(t *testing.T) {
	store, h, _ := newToolTestStack(t)
	router := gin.New()
	router.GET("/api/v1/worlds", h.ListWorlds)
	router.GET("/api/v1/worlds/:id", h.GetWorld)
	router.POST("/api/v1/worlds", h.SaveWorld)
	router.PUT("/api/v1/worlds/:id", h.SaveWorld)
	router.DELETE("/api/v1/worlds/:id", h.DeleteWorld)

	// List contains preset worlds plus our test world
	rec := doJSON(router, http.MethodGet, "/api/v1/worlds", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list worlds status=%d", rec.Code)
	}
	var list []model.World
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, w := range list {
		if w.ID == "tool-world" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected tool-world in list, got %+v", list)
	}

	// Get by id
	rec = doJSON(router, http.MethodGet, "/api/v1/worlds/tool-world", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get world status=%d", rec.Code)
	}
	if rec2 := doJSON(router, http.MethodGet, "/api/v1/worlds/ghost", ""); rec2.Code != http.StatusNotFound {
		t.Errorf("missing world should be 404, got %d", rec2.Code)
	}

	// Save new world; title required
	if rec := doJSON(router, http.MethodPost, "/api/v1/worlds", `{"current_location":"x"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("save without title should be 400, got %d", rec.Code)
	}
	rec = doJSON(router, http.MethodPost, "/api/v1/worlds", `{"title":"新建世界","current_location":"酒馆"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("save world status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := decodeData(t, rec)
	if created["title"] != "新建世界" {
		t.Errorf("saved title=%v", created["title"])
	}

	// Partial update preserves omitted fields (title fallback)
	rec = doJSON(router, http.MethodPut, "/api/v1/worlds/tool-world", `{"description":"新描述"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("partial save status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, err := store.GetWorld("tool-world")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "测试大世界" || got.Description != "新描述" {
		t.Errorf("partial save should keep title and set description, got %+v", got)
	}

	// Delete
	rec = doJSON(router, http.MethodDelete, "/api/v1/worlds/tool-world", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status=%d", rec.Code)
	}
	if rec = doJSON(router, http.MethodGet, "/api/v1/worlds/tool-world", ""); rec.Code != http.StatusNotFound {
		t.Errorf("deleted world should be 404, got %d", rec.Code)
	}
}
