package service

import (
	"fmt"
	"qingzhou/server/internal/model"
	"regexp"
	"strconv"
	"strings"
)

type ToolResult struct {
	Success    bool   `json:"success"`
	ActionType string `json:"action_type"` // "buy", "sell", "use", "deposit", "withdraw", "drop"
	ItemName   string `json:"item_name,omitempty"`
	Message    string `json:"message"`
	DeltaGold  int    `json:"delta_gold,omitempty"`
	DeltaHP    int    `json:"delta_hp,omitempty"`
}

type ToolEngine struct{}

func NewToolEngine() *ToolEngine {
	return &ToolEngine{}
}

// EnsureStructuredInventory synchronizes legacy string inventory into structured inventory items
func (te *ToolEngine) EnsureStructuredInventory(world *model.World) {
	if len(world.Player.InventoryItems) == 0 && len(world.Player.Inventory) > 0 {
		for i, name := range world.Player.Inventory {
			trimmed := strings.TrimSpace(name)
			if trimmed == "" {
				continue
			}

			// Parse count if name has "x2" or "x3"
			count := 1
			re := regexp.MustCompile(`^(.*?)\s*[xX*](\d+)$`)
			matches := re.FindStringSubmatch(trimmed)
			cleanName := trimmed
			if len(matches) == 3 {
				cleanName = strings.TrimSpace(matches[1])
				if parsedCount, err := strconv.Atoi(matches[2]); err == nil && parsedCount > 0 {
					count = parsedCount
				}
			}

			itemType := "misc"
			effect := ""
			desc := "随身携带的物品"
			price := 10

			if strings.Contains(cleanName, "剑") || strings.Contains(cleanName, "刀") || strings.Contains(cleanName, "弓") || strings.Contains(cleanName, "弩") {
				itemType = "weapon"
				effect = "equip:attack"
				desc = "坚固锋利的防身武器"
				price = 45
			} else if strings.Contains(cleanName, "粮") || strings.Contains(cleanName, "酒") || strings.Contains(cleanName, "药") || strings.Contains(cleanName, "膏") || strings.Contains(cleanName, "肉") {
				itemType = "consumable"
				effect = "heal:20"
				desc = "可食用的干粮或治疗药剂，食用后恢复体力与生命值"
				price = 15
			} else if strings.Contains(cleanName, "甲") || strings.Contains(cleanName, "袍") || strings.Contains(cleanName, "斗篷") {
				itemType = "armor"
				effect = "buff:defense"
				desc = "保暖御寒与抵御创伤的装备"
				price = 35
			}

			world.Player.InventoryItems = append(world.Player.InventoryItems, model.InventoryItem{
				ID:          fmt.Sprintf("item_init_%d", i+1),
				Name:        cleanName,
				Count:       count,
				Type:        itemType,
				Price:       price,
				Description: desc,
				Effect:      effect,
			})
		}
	}
	te.SyncStringInventory(world)
}

// SyncStringInventory ensures world.Player.Inventory (string list) reflects InventoryItems
func (te *ToolEngine) SyncStringInventory(world *model.World) {
	strList := make([]string, 0, len(world.Player.InventoryItems))
	for _, item := range world.Player.InventoryItems {
		if item.Count > 1 {
			strList = append(strList, fmt.Sprintf("%s x%d", item.Name, item.Count))
		} else {
			strList = append(strList, item.Name)
		}
	}
	world.Player.Inventory = strList
}

// ExecuteUseItem uses a consumable from player inventory deterministically
func (te *ToolEngine) ExecuteUseItem(world *model.World, itemName string) (*ToolResult, error) {
	te.EnsureStructuredInventory(world)

	cleanTarget := strings.TrimSpace(itemName)
	foundIdx := -1
	for i, item := range world.Player.InventoryItems {
		if strings.EqualFold(item.Name, cleanTarget) || strings.Contains(item.Name, cleanTarget) || strings.Contains(cleanTarget, item.Name) {
			foundIdx = i
			break
		}
	}

	if foundIdx < 0 {
		return &ToolResult{
			Success:    false,
			ActionType: "use",
			ItemName:   itemName,
			Message:    fmt.Sprintf("使用失败！您的行囊中并没有【%s】，无法使用。", itemName),
		}, nil
	}

	targetItem := &world.Player.InventoryItems[foundIdx]
	deltaHP := 0
	effectMsg := ""

	// Process Effect
	if strings.Contains(targetItem.Effect, "heal:") {
		parts := strings.Split(targetItem.Effect, "heal:")
		if len(parts) > 1 {
			amt, _ := strconv.Atoi(strings.Split(parts[1], ";")[0])
			if amt > 0 {
				oldHP := world.Player.HP
				world.Player.HP += amt
				if world.Player.MaxHP > 0 && world.Player.HP > world.Player.MaxHP {
					world.Player.HP = world.Player.MaxHP
				}
				deltaHP = world.Player.HP - oldHP
				effectMsg += fmt.Sprintf("，生命值恢复了 %d 点（当前: %d/%d）", deltaHP, world.Player.HP, world.Player.MaxHP)
			}
		}
	}

	if strings.Contains(targetItem.Effect, "buff:") {
		buffName := targetItem.Name + "护佑"
		world.Player.Status = "处于【" + buffName + "】状态"
		effectMsg += fmt.Sprintf("，获得了【%s】增益效果", buffName)
	}

	// Consume item
	targetItem.Count--
	usedName := targetItem.Name
	if targetItem.Count <= 0 {
		world.Player.InventoryItems = append(world.Player.InventoryItems[:foundIdx], world.Player.InventoryItems[foundIdx+1:]...)
	}
	te.SyncStringInventory(world)

	msg := fmt.Sprintf("【系统工具回执】您使用了【%s】%s。", usedName, effectMsg)
	return &ToolResult{
		Success:    true,
		ActionType: "use",
		ItemName:   usedName,
		Message:    msg,
		DeltaHP:    deltaHP,
	}, nil
}

// ExecuteBuyItem buys an item from the current location / merchant deterministically
func (te *ToolEngine) ExecuteBuyItem(world *model.World, itemIdentifier string, count int) (*ToolResult, error) {
	failure := func(name, message string) (*ToolResult, error) {
		return &ToolResult{Success: false, ActionType: "buy", ItemName: name, Message: message}, nil
	}
	if count <= 0 {
		return failure(itemIdentifier, "购买失败！购买数量必须大于零。")
	}

	// Do not normalize inventory until all validation has succeeded.
	cleanIdent := strings.TrimSpace(itemIdentifier)
	locIndex, itemIndex := -1, -1
	for li := range world.Locations {
		for si := range world.Locations[li].ShopItems {
			item := world.Locations[li].ShopItems[si]
			if item.ID == cleanIdent || strings.EqualFold(item.Name, cleanIdent) || strings.Contains(item.Name, cleanIdent) || strings.Contains(cleanIdent, item.Name) {
				locIndex, itemIndex = li, si
				break
			}
		}
		if locIndex >= 0 {
			break
		}
	}
	if locIndex < 0 {
		return failure(itemIdentifier, fmt.Sprintf("购买失败！周围货架或商人处没有名为【%s】的商品。", itemIdentifier))
	}
	item := world.Locations[locIndex].ShopItems[itemIndex]
	if item.Price < 0 {
		return failure(item.Name, "购买失败！商品价格无效。")
	}
	if item.Stock < -1 {
		return failure(item.Name, "购买失败！商品库存无效。")
	}
	if item.Stock >= 0 && item.Stock < count {
		return failure(item.Name, fmt.Sprintf("购买失败！【%s】库存不足。", item.Name))
	}
	maxInt := int(^uint(0) >> 1)
	if item.Price != 0 && count > maxInt/item.Price {
		return failure(item.Name, "购买失败！订单金额超出有效范围。")
	}
	totalPrice := item.Price * count
	if world.Player.Gold < totalPrice {
		return failure(item.Name, fmt.Sprintf("购买失败！购买 %d 件【%s】需支付 %d 金币，但您随身仅有 %d 金币，资金不足！", count, item.Name, totalPrice, world.Player.Gold))
	}

	inventory := append([]model.InventoryItem(nil), world.Player.InventoryItems...)
	foundInInventory := false
	for i := range inventory {
		if strings.EqualFold(inventory[i].Name, item.Name) {
			if inventory[i].Count > maxInt-count {
				return failure(item.Name, "购买失败！物品堆叠数量超出有效范围。")
			}
			inventory[i].Count += count
			foundInInventory = true
			break
		}
	}
	if !foundInInventory {
		inventory = append(inventory, model.InventoryItem{ID: "item_bought_" + item.ID, Name: item.Name, Count: count, Type: item.Type, Price: item.Price, Description: item.Description, Effect: item.Effect})
	}

	world.Player.Gold -= totalPrice
	world.Player.InventoryItems = inventory
	if item.Stock >= 0 {
		world.Locations[locIndex].ShopItems[itemIndex].Stock -= count
	}
	te.SyncStringInventory(world)
	msg := fmt.Sprintf("【系统交易回执】成功购买【%s】x%d，扣除 %d 金币。当前随身金币: %d G，银行储蓄: %d G。", item.Name, count, totalPrice, world.Player.Gold, world.Player.BankGold)
	return &ToolResult{Success: true, ActionType: "buy", ItemName: item.Name, Message: msg, DeltaGold: -totalPrice}, nil
}

// ExecuteSellItem sells an item from player inventory for gold
func (te *ToolEngine) ExecuteSellItem(world *model.World, itemName string, count int) (*ToolResult, error) {
	te.EnsureStructuredInventory(world)
	if count <= 0 {
		count = 1
	}

	cleanTarget := strings.TrimSpace(itemName)
	foundIdx := -1
	for i, item := range world.Player.InventoryItems {
		if strings.EqualFold(item.Name, cleanTarget) || strings.Contains(item.Name, cleanTarget) || strings.Contains(cleanTarget, item.Name) {
			foundIdx = i
			break
		}
	}

	if foundIdx < 0 {
		return &ToolResult{
			Success:    false,
			ActionType: "sell",
			ItemName:   itemName,
			Message:    fmt.Sprintf("出售失败！您的行囊中并没有【%s】。", itemName),
		}, nil
	}

	targetItem := &world.Player.InventoryItems[foundIdx]
	if targetItem.Count < count {
		count = targetItem.Count
	}

	unitPrice := targetItem.Price / 2
	if unitPrice <= 0 {
		unitPrice = 1
	}
	totalGain := unitPrice * count

	targetItem.Count -= count
	soldName := targetItem.Name
	if targetItem.Count <= 0 {
		world.Player.InventoryItems = append(world.Player.InventoryItems[:foundIdx], world.Player.InventoryItems[foundIdx+1:]...)
	}
	world.Player.Gold += totalGain
	te.SyncStringInventory(world)

	msg := fmt.Sprintf("【系统交易回执】成功出售【%s】x%d，换得 %d 金币。当前随身金币: %d G。",
		soldName, count, totalGain, world.Player.Gold)

	return &ToolResult{
		Success:    true,
		ActionType: "sell",
		ItemName:   soldName,
		Message:    msg,
		DeltaGold:  totalGain,
	}, nil
}

// ExecuteBankDeposit transfers cash gold into bank savings
func (te *ToolEngine) ExecuteBankDeposit(world *model.World, amount int) (*ToolResult, error) {
	if amount <= 0 {
		return &ToolResult{
			Success:    false,
			ActionType: "deposit",
			Message:    "存款金额必须大于 0！",
		}, nil
	}

	if world.Player.Gold < amount {
		return &ToolResult{
			Success:    false,
			ActionType: "deposit",
			Message:    fmt.Sprintf("钱庄存款失败！您打算存入 %d 金币，但随身现金仅有 %d 金币，现金不足。", amount, world.Player.Gold),
		}, nil
	}

	world.Player.Gold -= amount
	world.Player.BankGold += amount

	msg := fmt.Sprintf("【钱庄存根】存入 %d 金币至保险库。当前随身现金: %d G，钱庄储蓄: %d G。",
		amount, world.Player.Gold, world.Player.BankGold)

	return &ToolResult{
		Success:    true,
		ActionType: "deposit",
		Message:    msg,
		DeltaGold:  -amount,
	}, nil
}

// ExecuteBankWithdraw transfers savings from bank into cash gold
func (te *ToolEngine) ExecuteBankWithdraw(world *model.World, amount int) (*ToolResult, error) {
	if amount <= 0 {
		return &ToolResult{
			Success:    false,
			ActionType: "withdraw",
			Message:    "取款金额必须大于 0！",
		}, nil
	}

	if world.Player.BankGold < amount {
		return &ToolResult{
			Success:    false,
			ActionType: "withdraw",
			Message:    fmt.Sprintf("钱庄支取失败！您打算取出 %d 金币，但钱庄储蓄账户中仅有 %d 金币，存款不足。", amount, world.Player.BankGold),
		}, nil
	}

	world.Player.BankGold -= amount
	world.Player.Gold += amount

	msg := fmt.Sprintf("【钱庄存根】支取 %d 金币现金。当前随身现金: %d G，钱庄剩余储蓄: %d G。",
		amount, world.Player.Gold, world.Player.BankGold)

	return &ToolResult{
		Success:    true,
		ActionType: "withdraw",
		Message:    msg,
		DeltaGold:  amount,
	}, nil
}

// ExecuteDropItem drops an item from the inventory
func (te *ToolEngine) ExecuteDropItem(world *model.World, itemName string, count int) (*ToolResult, error) {
	te.EnsureStructuredInventory(world)
	if count <= 0 {
		count = 1
	}

	cleanTarget := strings.TrimSpace(itemName)
	foundIdx := -1
	for i, item := range world.Player.InventoryItems {
		if strings.EqualFold(item.Name, cleanTarget) || strings.Contains(item.Name, cleanTarget) {
			foundIdx = i
			break
		}
	}

	if foundIdx < 0 {
		return &ToolResult{
			Success:    false,
			ActionType: "drop",
			ItemName:   itemName,
			Message:    fmt.Sprintf("丢弃失败！行囊中没有【%s】。", itemName),
		}, nil
	}

	target := &world.Player.InventoryItems[foundIdx]
	target.Count -= count
	droppedName := target.Name
	if target.Count <= 0 {
		world.Player.InventoryItems = append(world.Player.InventoryItems[:foundIdx], world.Player.InventoryItems[foundIdx+1:]...)
	}
	te.SyncStringInventory(world)

	return &ToolResult{
		Success:    true,
		ActionType: "drop",
		ItemName:   droppedName,
		Message:    fmt.Sprintf("已从行囊中丢弃【%s】。", droppedName),
	}, nil
}

// ParseAndExecuteNaturalIntent detects if user entered shop/inventory/bank intents and executes them deterministically
func (te *ToolEngine) ParseAndExecuteNaturalIntent(world *model.World, actionText string) (*ToolResult, bool) {
	te.EnsureStructuredInventory(world)
	action := strings.TrimSpace(actionText)

	// 1. Bank Deposit pattern: "存入 50 金币", "存50块钱", "把30金币存进钱庄"
	depositRe := regexp.MustCompile(`(?:存入|存进|存到|存入钱庄|存入银行|存)\s*(\d+)\s*(?:枚|个)?(?:金币|块钱|G|Credits)?`)
	if m := depositRe.FindStringSubmatch(action); len(m) == 2 {
		if amt, err := strconv.Atoi(m[1]); err == nil && amt > 0 {
			res, _ := te.ExecuteBankDeposit(world, amt)
			return res, true
		}
	}

	// 2. Bank Withdraw pattern: "取出 50 金币", "取30块钱", "支取 20 金币"
	withdrawRe := regexp.MustCompile(`(?:取出|支取|提款|从钱庄取|从银行取|取)\s*(\d+)\s*(?:枚|个)?(?:金币|块钱|G|Credits)?`)
	if m := withdrawRe.FindStringSubmatch(action); len(m) == 2 {
		if amt, err := strconv.Atoi(m[1]); err == nil && amt > 0 {
			res, _ := te.ExecuteBankWithdraw(world, amt)
			return res, true
		}
	}

	// 3. Buy pattern: "买一瓶麦芽热酒", "购买抗寒药水", "来一份烤鹿肉", "向老板买..."
	buyRe := regexp.MustCompile(`(?:购买|来一份|来一瓶|来个|来把|买一个|买一瓶|买一份|买把|买件|买下|买)\s*([^\s,，。！!]{1,15})`)
	if m := buyRe.FindStringSubmatch(action); len(m) == 2 {
		candidateItem := strings.TrimSpace(m[1])
		// Avoid false positives like "买东西"
		if candidateItem != "东西" && candidateItem != "点喝的" && candidateItem != "点吃的" && len(candidateItem) > 1 {
			res, _ := te.ExecuteBuyItem(world, candidateItem, 1)
			return res, true
		}
	}

	// 4. Use pattern: "喝下麦芽热酒", "使用治愈药膏", "服下抗寒药剂", "喝口酒"
	useRe := regexp.MustCompile(`(?:使用|喝下|服下|吃下|饮下|吞下|擦上|喝掉|吃掉|喝)\s*([^\s,，。！!]{1,15})`)
	if m := useRe.FindStringSubmatch(action); len(m) == 2 {
		candidateItem := strings.TrimSpace(m[1])
		if candidateItem != "水" && candidateItem != "空气" && len(candidateItem) > 1 {
			res, _ := te.ExecuteUseItem(world, candidateItem)
			return res, true
		}
	}

	return nil, false
}

// ResolveMovementIntent detects if the action or explicitMoveTo indicates traveling to another location in the world
func (te *ToolEngine) ResolveMovementIntent(world *model.World, actionText, explicitMoveTo string) (string, bool) {
	if world == nil || len(world.Locations) == 0 {
		return "", false
	}

	cleanAction := strings.TrimSpace(actionText)
	cleanExplicit := strings.TrimSpace(explicitMoveTo)

	// 1. Explicit moveTo provided
	if cleanExplicit != "" {
		if matched := matchWorldLocation(world, cleanExplicit); matched != "" {
			return matched, true
		}
	}

	// 2. Bracketed location name: 【...】
	reBracket := regexp.MustCompile(`【([^】]+)】`)
	bracketMatches := reBracket.FindAllStringSubmatch(cleanAction, -1)
	for _, m := range bracketMatches {
		if len(m) > 1 {
			candidate := strings.TrimSpace(m[1])
			if matched := matchWorldLocation(world, candidate); matched != "" {
				moveVerbs := []string{"动身", "前往", "去", "移步", "移动", "赶往", "来到", "走", "回", "折返", "步入", "转入"}
				hasVerb := false
				for _, v := range moveVerbs {
					if strings.Contains(cleanAction, v) {
						hasVerb = true
						break
					}
				}
				if hasVerb || len(cleanAction) <= len(candidate)+8 {
					return matched, true
				}
			}
		}
	}

	// 3. Movement verbs followed by location
	moveVerbs := []string{
		"动身前往", "动身去", "前往", "去往", "赶往", "移动到", "移步至",
		"步入", "走入", "转入", "来到", "走到", "回", "折返", "去",
	}

	for _, verb := range moveVerbs {
		if idx := strings.Index(cleanAction, verb); idx != -1 {
			after := strings.TrimSpace(cleanAction[idx+len(verb):])
			after = strings.TrimPrefix(after, "【")
			punctIdx := strings.IndexAny(after, "，,。！!？? ；;、】\n\r")
			candidate := after
			if punctIdx != -1 {
				candidate = strings.TrimSpace(after[:punctIdx])
			}
			if matched := matchWorldLocation(world, candidate); matched != "" {
				return matched, true
			}
		}
	}

	// 4. Any known location mentioned with movement verb
	for _, verb := range moveVerbs {
		if strings.Contains(cleanAction, verb) {
			for _, loc := range world.Locations {
				if strings.Contains(cleanAction, loc.Name) {
					return loc.Name, true
				}
				parts := strings.FieldsFunc(loc.Name, func(r rune) bool {
					return r == '与' || r == '·' || r == '、' || r == '和'
				})
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if len(p) >= 2 && strings.Contains(cleanAction, p) {
						return loc.Name, true
					}
					r := []rune(p)
					if len(r) >= 2 {
						prefix2 := string(r[:2])
						if strings.Contains(cleanAction, prefix2) {
							return loc.Name, true
						}
					}
				}
			}
		}
	}

	return "", false
}

// matchWorldLocation resolves a loose location query (name, wrapped name, token or prefix)
// to an existing world location. Empty string means no confident match.
func matchWorldLocation(world *model.World, query string) string {
	query = strings.Trim(query, "【】「」“”‘’\"' \t\r\n")
	if query == "" {
		return ""
	}
	// 1. Exact match
	for _, loc := range world.Locations {
		if loc.Name == query {
			return loc.Name
		}
	}
	// 2. Contains match with connected locations of current location first
	for _, loc := range world.Locations {
		if loc.Name == world.CurrentLocation {
			for _, conn := range loc.Connected {
				if conn == query || strings.Contains(conn, query) || strings.Contains(query, conn) {
					return conn
				}
			}
		}
	}
	// 3. Contains match with all locations in world
	for _, loc := range world.Locations {
		if strings.Contains(loc.Name, query) || strings.Contains(query, loc.Name) {
			return loc.Name
		}
	}
	// 4. Token/prefix match (e.g. "沁芳闸" vs "沁芳亭闸与滴翠亭", "芦雪庵" vs "芦雪庵与暖香坞")
	for _, loc := range world.Locations {
		parts := strings.FieldsFunc(loc.Name, func(r rune) bool {
			return r == '与' || r == '·' || r == '、' || r == '和'
		})
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if len(p) >= 2 && (strings.Contains(query, p) || strings.Contains(p, query)) {
				return loc.Name
			}
			// 2-rune prefix match (e.g. "沁芳" in "沁芳闸" and "沁芳亭闸")
			r := []rune(p)
			if len(r) >= 2 {
				prefix2 := string(r[:2])
				if strings.Contains(query, prefix2) {
					return loc.Name
				}
			}
		}
	}
	// 5. Keyword and number match: "顶层33F私人Penthouse" vs "顶层33F天际奢华复式私邸 (Penthouse)"
	if matched := matchLocationByKeywords(world, query); matched != "" {
		return matched
	}
	return ""
}

// matchLocationByKeywords scores locations by shared keywords and room/floor numbers so that
// loose player phrasing still lands on the intended place.
func matchLocationByKeywords(world *model.World, query string) string {
	tokens := locationKeywords(query)
	if len(tokens) == 0 {
		return ""
	}

	best := ""
	bestScore := 0
	for _, loc := range world.Locations {
		name := normalizeForMatch(loc.Name)
		score := 0
		for _, token := range tokens {
			if strings.Contains(name, token) {
				score += len([]rune(token))
			}
		}
		if score > bestScore {
			bestScore = score
			best = loc.Name
		}
	}
	// Require a reasonably specific hit: either a number or at least a 2-rune keyword.
	if bestScore < 2 {
		return ""
	}
	return best
}

// locationKeywords extracts alphanumeric tokens (floors, room numbers) and CJK keywords.
func locationKeywords(query string) []string {
	normalized := normalizeForMatch(query)
	if normalized == "" {
		return nil
	}

	seen := make(map[string]bool)
	var tokens []string
	add := func(token string) {
		if len([]rune(token)) < 2 || seen[token] {
			return
		}
		seen[token] = true
		tokens = append(tokens, token)
	}

	// Numbers / floors: 33f, 701, 1202.
	current := ""
	for _, r := range normalized {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') {
			current += string(r)
			continue
		}
		add(current)
		current = ""
	}
	add(current)

	// CJK runs of 2+ runes (skip stop words).
	for _, part := range strings.FieldsFunc(normalized, func(r rune) bool {
		return r < 0x4e00 || r > 0x9fff
	}) {
		runes := []rune(part)
		if len(runes) < 2 {
			continue
		}
		if locationStopWords[part] {
			continue
		}
		add(part)
	}
	return tokens
}

var locationStopWords = map[string]bool{
	"前往": true, "立刻": true, "马上": true, "现在": true, "我们": true, "你们": true,
	"他们": true, "她们": true, "一起": true, "继续": true, "深谈": true, "私人": false,
}

func normalizeForMatch(text string) string {
	text = strings.ToLower(text)
	var b strings.Builder
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'z', r >= 0x4e00 && r <= 0x9fff:
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	return b.String()
}
